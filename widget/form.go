package widget

import (
	"cmp"
	"errors"
	"reflect"
	"slices"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/internal/kids"
	"github.com/belluikit/bellui/v2/internal/listen"
	"github.com/belluikit/bellui/v2/internal/own"
	"github.com/belluikit/bellui/v2/internal/same"
	"github.com/belluikit/bellui/v2/internal/tree"
	internalWidget "github.com/belluikit/bellui/v2/internal/widget"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/theme"
)

// errFormItemInitialState defines the error if the initial validation for a FormItem result
// in an error
var errFormItemInitialState = errors.New("widget.FormItem initial state error")

// FormItem provides the details for a row in a form
type FormItem struct {
	Text   string
	Widget core.CanvasObject

	// Since: 1.0
	HintText string

	validationError error
	invalid         bool
	helperOutput    *canvas.Text
	wasFocused      bool
}

// NewFormItem creates a new form item with the specified label text and input widget
func NewFormItem(text string, widget core.CanvasObject) *FormItem {
	return &FormItem{Text: text, Widget: widget}
}

var (
	_ bellui.Validatable = (*Form)(nil)
	_ core.Accessible    = (*Form)(nil)
)

// Form widget is two column grid where each row has a label and a widget (usually an input).
// The last row of the grid will contain the appropriate form control buttons if any should be shown.
// SetOnSubmit will set the submit button to be visible and call back the function when tapped.
// SetOnCancel will do the same for a cancel button.
// Setting either to nil will remove its button.
type Form struct {
	BaseWidget

	items       []*FormItem
	submitText  string
	cancelText  string
	orientation Orientation

	onSubmit        func()
	submitListeners listen.List[func()]
	onCancel        func()
	cancelListeners listen.List[func()]

	rows         []formRow // what itemGrid shows
	itemGrid     *bellui.Container
	buttonBox    *bellui.Container
	cancelButton *Button
	submitButton *Button

	disabled bool
	// disabledItems holds the item widgets Disable switched off, for Enable
	// to switch back on: an item the app disabled itself stays disabled
	// (#1403).
	disabledItems []core.Disableable

	onValidationChanged func(error)
	validationError     error
}

// formRow is an item of a form, and the two objects that show it.
type formRow struct {
	item         *FormItem
	label, input core.CanvasObject
}

// AccessibleRole returns [core.RoleForm].
func (f *Form) AccessibleRole() core.AccessibleRole { return core.RoleForm }

// AccessibleLabel returns an empty string; forms have no intrinsic label.
func (f *Form) AccessibleLabel() string { return "" }

// Append adds a new row to the form, using the text as a label next to the specified Widget
func (f *Form) Append(text string, widget core.CanvasObject) {
	item := &FormItem{Text: text, Widget: widget}
	f.AppendItem(item)
}

// AppendItem adds the specified row to the end of the Form
func (f *Form) AppendItem(item *FormItem) {
	own.Check()
	f.ExtendBaseWidget(f) // could be called before render
	f.items = append(f.items, item)
	f.disableItems()
	f.stateChanged(tree.Layout)
}

// MinSize returns the size that this widget should not shrink below
func (f *Form) MinSize() geo.Size {
	f.ExtendBaseWidget(f)
	return f.BaseWidget.MinSize()
}

// HeightForWidth is the height the widget needs at width.
//
// Since: 2.0
func (f *Form) HeightForWidth(width float32) float32 {
	f.ExtendBaseWidget(f)
	return f.BaseWidget.HeightForWidth(width)
}

// Enable enables the form: its buttons, and the items Disable disabled. An
// item the app disabled itself stays disabled.
//
// Since: 1.0
func (f *Form) Enable() {
	f.disabled = false
	for _, d := range f.disabledItems {
		d.Enable()
	}
	f.disabledItems = nil
	if f.cancelButton == nil {
		return // not rendered yet: CreateRenderer applies the state
	}
	f.cancelButton.Enable()
	f.checkValidation(nil) // as the form may be invalid
	f.stateChanged(tree.Layout)
}

// Disable disables the form: submitting it, and every item widget that can
// be disabled, as a disabled container does with its content. The labels and
// helper text take the disabled colour. It disabled only the submit and cancel
// buttons, so a form in a disabled tab kept live-looking fields and labels
// (#1403). An item added while the form is disabled is disabled when the form
// next refreshes.
//
// Since: 1.0
func (f *Form) Disable() {
	f.disabled = true
	f.disableItems()
	if f.cancelButton == nil {
		return // not rendered yet: CreateRenderer applies the state
	}
	f.submitButton.Disable()
	f.cancelButton.Disable()
	f.stateChanged(tree.Layout)
}

// disableItems disables, and records, each enabled item widget while the form
// is disabled.
func (f *Form) disableItems() {
	if !f.disabled {
		return
	}
	for _, item := range f.items {
		d, ok := item.Widget.(core.Disableable)
		if !ok || d.Disabled() {
			continue // not disableable, or the app's own, or ours already
		}
		d.Disable()
		f.disabledItems = append(f.disabledItems, d)
	}
}

// Disabled returns whether the form is disabled.
// Note that, if the form fails validation, the submit button may be
// disabled even if this method returns true.
//
// Since: 1.0
func (f *Form) Disabled() bool {
	return f.disabled
}

// SetOnValidationChanged is intended for parent widgets or containers to hook into the validation.
// The function might be overwritten by a parent that cares about child validation (e.g. widget.Form)
func (f *Form) SetOnValidationChanged(callback func(error)) {
	f.onValidationChanged = callback
}

// Validate validates the entire form and returns the first error that is encountered.
func (f *Form) Validate() error {
	for _, item := range f.items {
		if w, ok := item.Widget.(bellui.Validatable); ok {
			if err := w.Validate(); err != nil {
				return err
			}
		}
	}
	return nil
}

func (f *Form) createInput(item *FormItem) core.CanvasObject {
	_, ok := item.Widget.(bellui.Validatable)
	if item.HintText == "" {
		if !ok {
			return item.Widget
		}
		if !f.itemWidgetHasValidator(item.Widget) { // we don't have validation
			return item.Widget
		}
	}

	th := f.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	text := canvas.NewText(item.HintText, th.Color(theme.ColorNameOnSurfaceVariant, v))
	text.SetTextSize(th.Size(theme.SizeNameCaptionText))
	item.helperOutput = text
	f.updateHelperText(item)
	textContainer := bellui.NewContainer(nil, text)
	return bellui.NewContainer(formItemLayout{form: f}, item.Widget, textContainer)
}

func (f *Form) itemWidgetHasValidator(w core.CanvasObject) bool {
	value := reflect.ValueOf(w).Elem()
	validatorField := value.FieldByName("Validator")
	if validatorField == (reflect.Value{}) {
		return false
	}
	validator, ok := validatorField.Interface().(bellui.StringValidator)
	if !ok {
		return false
	}
	return validator != nil
}

func (f *Form) createLabel(text string) core.CanvasObject {
	th := f.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()
	label := canvas.NewText(text, th.Color(theme.ColorNameOnSurface, v))
	label.SetAlignment(bellui.TextAlignTrailing)
	label.SetTextSize(th.Size(theme.SizeNameText))
	label.SetTextStyle(bellui.TextStyle{Bold: true})
	if f.isVertical() {
		label.SetAlignment(bellui.TextAlignLeading)
	}

	return bellui.NewContainer(&formLabelLayout{form: f}, label)
}

func (f *Form) updateButtons() {
	// set visibility on the buttons
	if f.onCancel == nil {
		f.cancelButton.Hide()
	} else {
		f.cancelButton.SetText(cmp.Or(f.cancelText, "Cancel"))
		f.cancelButton.Show()
	}
	if f.onSubmit == nil {
		f.submitButton.Hide()
	} else {
		f.submitButton.SetText(cmp.Or(f.submitText, "Submit"))
		f.submitButton.Show()
	}
	if f.onCancel == nil && f.onSubmit == nil {
		f.buttonBox.Hide()
	} else {
		f.buttonBox.Show()
	}
}

func (f *Form) checkValidation(err error) {
	if err != nil {
		f.submitButton.Disable()
		return
	}

	for _, item := range f.items {
		if item.invalid {
			f.submitButton.Disable()
			return
		}
	}

	if !f.disabled {
		f.submitButton.Enable()
	}
}

// ensureRenderItems gives each item a row. One that has a row already keeps it.
func (f *Form) ensureRenderItems() {
	if slices.EqualFunc(f.rows, f.items, func(row formRow, item *FormItem) bool { return row.item == item }) {
		return
	}

	before := f.rows
	f.rows = make([]formRow, 0, len(f.items))
	objects := make([]core.CanvasObject, 0, len(f.items)*2)
	for _, item := range f.items {
		i := slices.IndexFunc(before, func(row formRow) bool { return row.item == item })
		if i >= 0 {
			f.rows = append(f.rows, before[i])
		} else {
			row := formRow{item: item, label: f.createLabel(item.Text)}
			f.setUpValidation(item)
			row.input = f.createInput(item)
			f.rows = append(f.rows, row)
		}
		row := f.rows[len(f.rows)-1]
		objects = append(objects, row.label, row.input)
	}
	kids.Set(f.itemGrid, objects)
	if len(before) == 0 {
		return
	}

	// One that left may have been what kept the form from being valid.
	if err := f.validationError; err != nil && err != errFormItemInitialState &&
		!slices.ContainsFunc(f.items, func(item *FormItem) bool { return item.invalid && errors.Is(item.validationError, err) }) {
		f.setValidationError(nil)
	}
	f.checkValidation(nil)
}

func (f *Form) isVertical() bool {
	if f.orientation == Vertical {
		return true
	} else if f.orientation == Horizontal {
		return false
	}

	dev := bellui.CurrentDevice()
	if dev.IsMobile() {
		orient := dev.Orientation()
		return orient == bellui.OrientationVertical || orient == bellui.OrientationVerticalUpsideDown
	}

	return false
}

func (f *Form) setUpValidation(item *FormItem) {
	updateValidation := func(err error) {
		if !slices.Contains(f.items, item) {
			return // it left the form
		}
		if err == errFormItemInitialState {
			return
		}
		item.validationError = err
		item.invalid = err != nil
		f.setValidationError(err)
		f.checkValidation(err)
		if f.updateHelperText(item) {
			// The item grew or shrank by the helper line: lay the form out
			// again, or a same-size resize leaves the old layout (#1403).
			f.Refresh()
		}
	}
	if w, ok := item.Widget.(bellui.Validatable); ok {
		item.invalid = w.Validate() != nil
		if e, ok := w.(*Entry); ok {
			e.onFocusChanged = func(bool) {
				updateValidation(e.validationError)
			}
			if e.hasValidator() && item.invalid {
				// set initial state error to guarantee next error (if triggers) is always different
				e.SetValidationError(errFormItemInitialState)
			}
		}
		w.SetOnValidationChanged(updateValidation)
	}
}

func (f *Form) setValidationError(err error) {
	if err == nil && f.validationError == nil {
		return
	}

	if !errors.Is(err, f.validationError) {
		if err == nil {
			for _, item := range f.items {
				if item.invalid {
					err = item.validationError
					break
				}
			}
		}
		f.validationError = err

		if f.onValidationChanged != nil {
			f.onValidationChanged(err)
		}
	}
}

// updateHelperText sets an item's hint or validation message, and reports
// whether the line was shown or hidden by it.
func (f *Form) updateHelperText(item *FormItem) bool {
	th := f.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	if item.helperOutput == nil {
		return false // testing probably, either way not rendered yet
	}
	wasVisible := item.helperOutput.Visible()
	showHintIfError := false
	if e, ok := item.Widget.(*Entry); ok {
		if !e.dirty || (e.focused && !item.wasFocused) {
			showHintIfError = true
		}
		if e.dirty && !e.focused {
			item.wasFocused = true
		}
	}

	if item.validationError == nil || showHintIfError {
		item.helperOutput.SetText(item.HintText)
		item.helperOutput.SetColor(th.Color(theme.ColorNameOnSurfaceVariant, v))
	} else {
		item.helperOutput.SetText(item.validationError.Error())
		item.helperOutput.SetColor(th.Color(theme.ColorNameError, v))
	}
	if f.disabled {
		item.helperOutput.SetColor(th.Color(theme.ColorNameDisabled, v)) // #1403
	}

	if item.helperOutput.Text() == "" {
		item.helperOutput.Hide()
	} else {
		item.helperOutput.Show()
	}
	item.helperOutput.Refresh()
	return item.helperOutput.Visible() != wasVisible
}

func (f *Form) updateLabels() {
	th := f.Theme()
	v := bellui.CurrentApp().Settings().ThemeVariant()

	for i, item := range f.items {
		idx := i * 2
		if idx >= len(kids.Of(f.itemGrid)) {
			break
		}
		c, ok := kids.Of(f.itemGrid)[idx].(*bellui.Container)
		if !ok || len(kids.Of(c)) == 0 {
			continue
		}
		l, ok := kids.Of(c)[0].(*canvas.Text)
		if !ok {
			continue
		}
		l.SetTextSize(th.Size(theme.SizeNameText))
		l.SetColor(th.Color(theme.ColorNameOnSurface, v))
		if dis, ok := item.Widget.(core.Disableable); f.disabled || ok && dis.Disabled() {
			l.SetColor(th.Color(theme.ColorNameDisabled, v))
		}

		l.SetText(item.Text)
		if f.isVertical() {
			l.SetAlignment(bellui.TextAlignLeading)
		} else {
			l.SetAlignment(bellui.TextAlignTrailing)
		}
		l.Refresh()
		f.updateHelperText(item)
	}
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (f *Form) CreateRenderer() core.WidgetRenderer {
	f.ExtendBaseWidget(f)
	th := f.Theme()
	f.cancelButton = &Button{icon: th.Icon(theme.IconNameCancel), onTapped: f.fireCancel}
	f.cancelButton.ExtendBaseWidget(f.cancelButton)
	f.submitButton = &Button{icon: th.Icon(theme.IconNameConfirm), onTapped: f.fireSubmit, importance: HighImportance}
	f.submitButton.ExtendBaseWidget(f.submitButton)
	if f.disabled {
		f.cancelButton.Disable()
		f.submitButton.Disable()
	}
	buttons := bellui.NewContainer(layout.NewGridLayoutWithRows(1), f.cancelButton, f.submitButton)
	f.buttonBox = bellui.NewContainer(layout.NewBorderLayout(nil, nil, nil, buttons), buttons)
	f.validationError = errFormItemInitialState // set initial state error to guarantee next error (if triggers) is always different

	f.itemGrid = &bellui.Container{}
	if f.isVertical() {
		kids.SetLayout(f.itemGrid, layout.NewVBoxLayout())
	} else {
		kids.SetLayout(f.itemGrid, layout.NewFormLayout())
	}
	content := bellui.NewContainer(layout.NewVBoxLayout(), f.itemGrid, f.buttonBox)
	f.rows = nil
	f.ensureRenderItems()
	f.updateButtons()
	f.updateLabels()
	f.checkValidation(nil) // will trigger a validation check for correct initial validation status
	return &formRenderer{SimpleRenderer: internalWidget.NewSimpleRenderer(content), form: f}
}

type formRenderer struct {
	*internalWidget.SimpleRenderer
	form *Form
}

func (r *formRenderer) Refresh() {
	f := r.form
	f.ensureRenderItems()
	f.disableItems() // one the app enabled meanwhile
	f.updateButtons()
	f.updateLabels()
	if f.isVertical() {
		kids.SetLayout(f.itemGrid, layout.NewVBoxLayout())
	} else {
		kids.SetLayout(f.itemGrid, layout.NewFormLayout())
	}

	r.SimpleRenderer.Refresh()
	canvas.Refresh(f.super())
}

// NewForm creates a new form widget with the specified rows of form items
// and (if any of them should be shown) a form controls row at the bottom
func NewForm(items ...*FormItem) *Form {
	form := &Form{items: slices.Clone(items)}
	form.ExtendBaseWidget(form)

	return form
}

// Items is the list of rows. It is a copy.
//
// Since: 2.0
func (f *Form) Items() []*FormItem {
	own.Check()
	return slices.Clone(f.items)
}

// SetItems replaces the rows. In a disabled form the new ones are disabled too,
// and those that leave it are enabled again if the form had disabled them. The
// items stay the app's own: after changing the text of one in place, call
// Refresh.
//
// Since: 2.0
func (f *Form) SetItems(items []*FormItem) {
	own.Check()
	if slices.Equal(f.items, items) {
		return
	}
	f.items = slices.Clone(items)
	f.disabledItems = slices.DeleteFunc(f.disabledItems, func(d core.Disableable) bool {
		left := !slices.ContainsFunc(f.items, func(item *FormItem) bool { return same.Value(item.Widget, d) })
		if left {
			d.Enable()
		}
		return left
	})
	f.disableItems()
	f.stateChanged(tree.Layout)
}

// OnSubmit is the handler [Form.SetOnSubmit] set, or nil.
//
// Since: 2.0
func (f *Form) OnSubmit() func() {
	own.Check()
	return f.onSubmit
}

// SetOnSubmit sets the one function to call when the submit button is tapped, in
// place of the one it had. The button shows while there is one. It belongs to
// whoever makes the form; other code uses [Form.AddSubmitListener].
//
// Since: 2.0
func (f *Form) SetOnSubmit(submit func()) {
	own.Check()
	shown := f.onSubmit != nil
	f.onSubmit = submit
	if shown != (submit != nil) {
		f.stateChanged(tree.Layout)
	}
}

// AddSubmitListener adds a function to call when the submit button is tapped,
// after the handler and the listeners added before. It does not show the button:
// a handler does. The function it returns removes it.
//
// Since: 2.0
func (f *Form) AddSubmitListener(submit func()) (remove func()) {
	own.Check()
	return f.submitListeners.Add(submit)
}

// fireSubmit tells the handler and then the listeners.
func (f *Form) fireSubmit() {
	if on := f.onSubmit; on != nil {
		on()
	}
	f.submitListeners.Each(func(submit func()) { submit() })
}

// OnCancel is the handler [Form.SetOnCancel] set, or nil.
//
// Since: 2.0
func (f *Form) OnCancel() func() {
	own.Check()
	return f.onCancel
}

// SetOnCancel sets the one function to call when the cancel button is tapped, in
// place of the one it had. The button shows while there is one. It belongs to
// whoever makes the form; other code uses [Form.AddCancelListener].
//
// Since: 2.0
func (f *Form) SetOnCancel(cancel func()) {
	own.Check()
	shown := f.onCancel != nil
	f.onCancel = cancel
	if shown != (cancel != nil) {
		f.stateChanged(tree.Layout)
	}
}

// AddCancelListener adds a function to call when the cancel button is tapped,
// after the handler and the listeners added before. It does not show the button:
// a handler does. The function it returns removes it.
//
// Since: 2.0
func (f *Form) AddCancelListener(cancel func()) (remove func()) {
	own.Check()
	return f.cancelListeners.Add(cancel)
}

// fireCancel tells the handler and then the listeners.
func (f *Form) fireCancel() {
	if on := f.onCancel; on != nil {
		on()
	}
	f.cancelListeners.Each(func(cancel func()) { cancel() })
}

// SubmitText is the label the app gave the submit button, or empty for the
// default.
//
// Since: 2.0
func (f *Form) SubmitText() string {
	own.Check()
	return f.submitText
}

// SetSubmitText sets the label of the submit button. Empty shows "Submit".
//
// Since: 2.0
func (f *Form) SetSubmitText(text string) {
	own.Check()
	if f.submitText == text {
		return
	}
	f.submitText = text
	f.stateChanged(tree.Layout)
}

// CancelText is the label the app gave the cancel button, or empty for the
// default.
//
// Since: 2.0
func (f *Form) CancelText() string {
	own.Check()
	return f.cancelText
}

// SetCancelText sets the label of the cancel button. Empty shows "Cancel".
//
// Since: 2.0
func (f *Form) SetCancelText(text string) {
	own.Check()
	if f.cancelText == text {
		return
	}
	f.cancelText = text
	f.stateChanged(tree.Layout)
}

// Orientation is how each label sits to its input.
//
// Since: 2.0
func (f *Form) Orientation() Orientation {
	own.Check()
	return f.orientation
}

// SetOrientation sets how each label sits to its input: Vertical puts it above,
// Horizontal, the default, beside, and Adaptive goes by how a mobile device is
// held.
//
// Since: 2.0
func (f *Form) SetOrientation(orientation Orientation) {
	own.Check()
	if f.orientation == orientation {
		return
	}
	f.orientation = orientation
	f.stateChanged(tree.Layout)
}

type formLabelLayout struct {
	form *Form
}

func (f formLabelLayout) Layout(objs []core.CanvasObject, size geo.Size) {
	innerPad := f.form.Theme().Size(theme.SizeNameInnerPadding)
	yPos := float32(0)
	if !f.form.isVertical() {
		yPos = innerPad
	}
	width := size.Width - f.sidePadding()
	objs[0].Move(geo.NewPos(innerPad, yPos))
	objs[0].Resize(geo.NewSize(width, objs[0].HeightForWidth(width)))
}

func (f formLabelLayout) MinSize(objs []core.CanvasObject) geo.Size {
	innerPad := f.form.Theme().Size(theme.SizeNameInnerPadding)
	min0 := objs[0].MinSize()

	if !f.form.isVertical() {
		min0 = min0.AddWidthHeight(innerPad, 0)
	}

	return min0.AddWidthHeight(innerPad, 0)
}

func (f formLabelLayout) HeightForWidth(objs []core.CanvasObject, width float32) float32 {
	return objs[0].HeightForWidth(width - f.sidePadding())
}

// sidePadding is the space beside the label.
func (f formLabelLayout) sidePadding() float32 {
	innerPad := f.form.Theme().Size(theme.SizeNameInnerPadding)
	if !f.form.isVertical() {
		return innerPad + innerPad
	}
	return innerPad
}

type formItemLayout struct {
	form *Form
}

func (f formItemLayout) Layout(objs []core.CanvasObject, size geo.Size) {
	innerPad := f.form.Theme().Size(theme.SizeNameInnerPadding)
	itemHeight := objs[0].HeightForWidth(size.Width)
	objs[0].Resize(geo.NewSize(size.Width, itemHeight))

	objs[1].Move(geo.NewPos(innerPad, itemHeight+innerPad/2))
	objs[1].Resize(geo.NewSize(size.Width, objs[1].MinSize().Width))
}

func (f formItemLayout) MinSize(objs []core.CanvasObject) geo.Size {
	min0 := objs[0].MinSize()
	return geo.NewSize(geo.Max(min0.Width, objs[1].MinSize().Width), min0.Height+f.hintHeight(objs))
}

func (f formItemLayout) HeightForWidth(objs []core.CanvasObject, width float32) float32 {
	return objs[0].HeightForWidth(width) + f.hintHeight(objs)
}

// hintHeight is the height of the hint under an item, 0 when it has none.
func (f formItemLayout) hintHeight(objs []core.CanvasObject) float32 {
	items := kids.Of(objs[1].(*bellui.Container))
	if len(items) == 0 || items[0].(*canvas.Text).Text() == "" {
		return 0
	}
	return objs[1].MinSize().Height + f.form.Theme().Size(theme.SizeNameInnerPadding)
}
