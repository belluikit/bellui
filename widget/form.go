package widget

import (
	"errors"
	"github.com/belluikit/bellui/internal/tree"
	"github.com/belluikit/bellui/internal/v2mode"
	"reflect"

	"github.com/belluikit/bellui"
	"github.com/belluikit/bellui/canvas"
	"github.com/belluikit/bellui/core"
	"github.com/belluikit/bellui/geo"
	"github.com/belluikit/bellui/internal/cache"
	"github.com/belluikit/bellui/layout"
	"github.com/belluikit/bellui/theme"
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
// Setting OnSubmit will set the submit button to be visible and call back the function when tapped.
// Setting OnCancel will do the same for a cancel button.
// If you change OnSubmit/OnCancel after the form is created and rendered, you need to call
// Refresh() to update the form with the correct buttons.
// Setting OnSubmit/OnCancel to nil will remove the buttons.
type Form struct {
	BaseWidget

	Items      []*FormItem
	OnSubmit   func() `json:"-"`
	OnCancel   func() `json:"-"`
	SubmitText string
	CancelText string

	// Orientation allows a form to be vertical (a single column), horizontal (default, label then input)
	// or to adapt according to the orientation of the mobile device (adaptive).
	//
	// Since: 1.0
	Orientation Orientation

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
	f.ExtendBaseWidget(f) // could be called before render

	f.Items = append(f.Items, item)
	if f.itemGrid != nil {
		f.itemGrid.Add(f.createLabel(item.Text))
		f.itemGrid.Add(f.createInput(item))
		f.setUpValidation(item.Widget, len(f.Items)-1)
	}

	f.Refresh()
}

// MinSize returns the size that this widget should not shrink below
func (f *Form) MinSize() geo.Size {
	f.ExtendBaseWidget(f)
	return f.BaseWidget.MinSize()
}

// Refresh updates the widget state when requested.
func (f *Form) Refresh() {
	f.ExtendBaseWidget(f)
	cache.Renderer(f.super()) // we are about to make changes to renderer created content... not great!
	f.ensureRenderItems()
	f.disableItems() // one appended while disabled
	f.updateButtons()
	f.updateLabels()

	if f.isVertical() {
		f.itemGrid.Layout = layout.NewVBoxLayout()
	} else {
		f.itemGrid.Layout = layout.NewFormLayout()
	}

	f.BaseWidget.Refresh()
	canvas.Refresh(f.super()) // refresh ourselves for BG color - the above updates the content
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
	f.Refresh()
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
	f.Refresh()
}

// disableItems disables, and records, each enabled item widget while the form
// is disabled.
func (f *Form) disableItems() {
	if !f.disabled {
		return
	}
	for _, item := range f.Items {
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
	for _, item := range f.Items {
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
	text.TextSize = th.Size(theme.SizeNameCaptionText)
	item.helperOutput = text
	f.updateHelperText(item)
	textContainer := &bellui.Container{Objects: []core.CanvasObject{text}}
	return &bellui.Container{Layout: formItemLayout{form: f}, Objects: []core.CanvasObject{item.Widget, textContainer}}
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
	label := &canvas.Text{
		Text:      text,
		Alignment: bellui.TextAlignTrailing,
		Color:     th.Color(theme.ColorNameOnSurface, v),
		TextSize:  th.Size(theme.SizeNameText),
		TextStyle: bellui.TextStyle{Bold: true},
	}
	if f.isVertical() {
		label.Alignment = bellui.TextAlignLeading
	}

	return &bellui.Container{Layout: &formLabelLayout{form: f}, Objects: []core.CanvasObject{label}}
}

func (f *Form) updateButtons() {
	if f.CancelText == "" {
		f.CancelText = "Cancel"
	}
	if f.SubmitText == "" {
		f.SubmitText = "Submit"
	}

	// set visibility on the buttons
	if f.OnCancel == nil {
		f.cancelButton.Hide()
	} else {
		f.cancelButton.SetText(f.CancelText)
		f.cancelButton.OnTapped = f.OnCancel
		f.cancelButton.Show()
	}
	if f.OnSubmit == nil {
		f.submitButton.Hide()
	} else {
		f.submitButton.SetText(f.SubmitText)
		f.submitButton.OnTapped = f.OnSubmit
		f.submitButton.Show()
	}
	if f.OnCancel == nil && f.OnSubmit == nil {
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

	for _, item := range f.Items {
		if item.invalid {
			f.submitButton.Disable()
			return
		}
	}

	if !f.disabled {
		f.submitButton.Enable()
	}
}

func (f *Form) ensureRenderItems() {
	done := len(f.itemGrid.Objects) / 2
	if done >= len(f.Items) {
		f.itemGrid.Objects = f.itemGrid.Objects[0 : len(f.Items)*2]
		if v2mode.Tree {
			tree.Mark(f.itemGrid)
		}
		return
	}

	adding := len(f.Items) - done
	objects := make([]core.CanvasObject, adding*2)
	off := 0
	for i, item := range f.Items {
		if i < done {
			continue
		}

		objects[off] = f.createLabel(item.Text)
		off++
		f.setUpValidation(item.Widget, i)
		objects[off] = f.createInput(item)
		off++
	}
	f.itemGrid.Objects = append(f.itemGrid.Objects, objects...)
	if v2mode.Tree {
		tree.Mark(f.itemGrid)
	}
}

func (f *Form) isVertical() bool {
	if f.Orientation == Vertical {
		return true
	} else if f.Orientation == Horizontal {
		return false
	}

	dev := bellui.CurrentDevice()
	if dev.IsMobile() {
		orient := dev.Orientation()
		return orient == bellui.OrientationVertical || orient == bellui.OrientationVerticalUpsideDown
	}

	return false
}

func (f *Form) setUpValidation(widget core.CanvasObject, i int) {
	updateValidation := func(err error) {
		if i >= len(f.Items) {
			return // called after form has been truncated
		}
		if err == errFormItemInitialState {
			return
		}
		f.Items[i].validationError = err
		f.Items[i].invalid = err != nil
		f.setValidationError(err)
		f.checkValidation(err)
		if f.updateHelperText(f.Items[i]) {
			// The item grew or shrank by the helper line: lay the form out
			// again, or a same-size resize leaves the old layout (#1403).
			f.Refresh()
		}
	}
	if w, ok := widget.(bellui.Validatable); ok {
		f.Items[i].invalid = w.Validate() != nil
		if e, ok := w.(*Entry); ok {
			e.onFocusChanged = func(bool) {
				updateValidation(e.validationError)
			}
			if e.hasValidator() && f.Items[i].invalid {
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
			for _, item := range f.Items {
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
		item.helperOutput.Text = item.HintText
		item.helperOutput.Color = th.Color(theme.ColorNameOnSurfaceVariant, v)
	} else {
		item.helperOutput.Text = item.validationError.Error()
		item.helperOutput.Color = th.Color(theme.ColorNameError, v)
	}
	if f.disabled {
		item.helperOutput.Color = th.Color(theme.ColorNameDisabled, v) // #1403
	}

	if item.helperOutput.Text == "" {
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

	for i, item := range f.Items {
		idx := i * 2
		if idx >= len(f.itemGrid.Objects) {
			break
		}
		c, ok := f.itemGrid.Objects[idx].(*bellui.Container)
		if !ok || len(c.Objects) == 0 {
			continue
		}
		l, ok := c.Objects[0].(*canvas.Text)
		if !ok {
			continue
		}
		l.TextSize = th.Size(theme.SizeNameText)
		l.Color = th.Color(theme.ColorNameOnSurface, v)
		if dis, ok := item.Widget.(core.Disableable); f.disabled || ok && dis.Disabled() {
			l.Color = th.Color(theme.ColorNameDisabled, v)
		}

		l.Text = item.Text
		if f.isVertical() {
			l.Alignment = bellui.TextAlignLeading
		} else {
			l.Alignment = bellui.TextAlignTrailing
		}
		l.Refresh()
		f.updateHelperText(item)
	}
}

// CreateRenderer is a private method to Bellui which links this widget to its renderer
func (f *Form) CreateRenderer() core.WidgetRenderer {
	f.ExtendBaseWidget(f)
	th := f.Theme()
	f.cancelButton = &Button{Icon: th.Icon(theme.IconNameCancel), OnTapped: f.OnCancel}
	f.cancelButton.ExtendBaseWidget(f.cancelButton)
	f.submitButton = &Button{Icon: th.Icon(theme.IconNameConfirm), OnTapped: f.OnSubmit, Importance: HighImportance}
	f.submitButton.ExtendBaseWidget(f.submitButton)
	if f.disabled {
		f.cancelButton.Disable()
		f.submitButton.Disable()
	}
	buttons := &bellui.Container{Layout: layout.NewGridLayoutWithRows(1), Objects: []core.CanvasObject{f.cancelButton, f.submitButton}}
	f.buttonBox = &bellui.Container{Layout: layout.NewBorderLayout(nil, nil, nil, buttons), Objects: []core.CanvasObject{buttons}}
	f.validationError = errFormItemInitialState // set initial state error to guarantee next error (if triggers) is always different

	f.itemGrid = &bellui.Container{Layout: layout.NewFormLayout()}
	if f.isVertical() {
		f.itemGrid.Layout = layout.NewVBoxLayout()
	} else {
		f.itemGrid.Layout = layout.NewFormLayout()
	}
	content := &bellui.Container{Layout: layout.NewVBoxLayout(), Objects: []core.CanvasObject{f.itemGrid, f.buttonBox}}
	renderer := NewSimpleRenderer(content)
	f.ensureRenderItems()
	f.updateButtons()
	f.updateLabels()
	f.checkValidation(nil) // will trigger a validation check for correct initial validation status
	return renderer
}

// NewForm creates a new form widget with the specified rows of form items
// and (if any of them should be shown) a form controls row at the bottom
func NewForm(items ...*FormItem) *Form {
	form := &Form{Items: items}
	form.ExtendBaseWidget(form)

	return form
}

type formLabelLayout struct {
	form *Form
}

func (f formLabelLayout) Layout(objs []core.CanvasObject, size geo.Size) {
	innerPad := f.form.Theme().Size(theme.SizeNameInnerPadding)
	xPad := innerPad
	yPos := float32(0)
	if !f.form.isVertical() {
		xPad += innerPad
		yPos = innerPad
	}
	objs[0].Move(geo.NewPos(innerPad, yPos))
	objs[0].Resize(geo.NewSize(size.Width-xPad, objs[0].MinSize().Height))
}

func (f formLabelLayout) MinSize(objs []core.CanvasObject) geo.Size {
	innerPad := f.form.Theme().Size(theme.SizeNameInnerPadding)
	min0 := objs[0].MinSize()

	if !f.form.isVertical() {
		min0 = min0.AddWidthHeight(innerPad, 0)
	}

	return min0.AddWidthHeight(innerPad, 0)
}

type formItemLayout struct {
	form *Form
}

func (f formItemLayout) Layout(objs []core.CanvasObject, size geo.Size) {
	innerPad := f.form.Theme().Size(theme.SizeNameInnerPadding)
	itemHeight := objs[0].MinSize().Height
	objs[0].Resize(geo.NewSize(size.Width, itemHeight))

	objs[1].Move(geo.NewPos(innerPad, itemHeight+innerPad/2))
	objs[1].Resize(geo.NewSize(size.Width, objs[1].MinSize().Width))
}

func (f formItemLayout) MinSize(objs []core.CanvasObject) geo.Size {
	innerPad := f.form.Theme().Size(theme.SizeNameInnerPadding)
	min0 := objs[0].MinSize()
	min1 := objs[1].MinSize()

	minWidth := geo.Max(min0.Width, min1.Width)
	height := min0.Height

	items := objs[1].(*bellui.Container).Objects
	if len(items) > 0 && items[0].(*canvas.Text).Text != "" {
		height += min1.Height + innerPad
	}
	return geo.NewSize(minWidth, height)
}
