package cache_test

import (
	"image/color"
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/canvas"
	"github.com/belluikit/bellui/v2/container"
	"github.com/belluikit/bellui/v2/core"
	"github.com/belluikit/bellui/v2/internal/cache"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/theme"
	"github.com/belluikit/bellui/v2/widget"

	"github.com/stretchr/testify/assert"
)

// A container has no renderer, so its part of a ThemeOverride's scope was
// released only when its window closed: a phone app, with one window, kept
// every screen it rebuilt under an override (#1065). The scope is a value
// in the object tree now, and a dropped one frees its content with the window open.
// The plain VBox is the control: it shows the test sees an object freed.
func TestADroppedThemeOverrideFreesItsContainer(t *testing.T) {
	for _, c := range []struct {
		name            string
		override, shown bool
	}{
		{"no override", false, false},
		{"never shown", true, false},
		{"shown then replaced", true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			test.NewApp()
			oldDuration := cache.ValidDuration
			cache.ValidDuration = -time.Nanosecond // entries are stamped already-expired against the current sample
			defer func() { cache.ValidDuration = oldDuration }()
			w := test.NewWindow(widget.NewLabel("first"))
			defer w.Close()

			freed := buildAndDrop(w, c.override, c.shown)
			cache.CleanCanvas(test.NewCanvas()) // the expiry sweep, without Clean's 10 s throttle; w stays open
			for range 5 {
				runtime.GC()
			}
			if freed.Value() != nil {
				t.Fatal("a dropped VBox is still held with its window open")
			}
		})
	}
}

// buildAndDrop makes a VBox, puts it under a ThemeOverride when override,
// shows that in w and replaces it when shown, and returns a weak pointer to
// the VBox.
func buildAndDrop(w bellui.Window, override, shown bool) weak.Pointer[bellui.Container] {
	box := container.NewVBox(widget.NewLabel("item"), canvas.NewRectangle(color.White))
	var content core.CanvasObject = box
	if override {
		content = container.NewThemeOverride(box, theme.DefaultTheme())
	}
	if shown {
		w.SetContent(content)
		w.Content().Refresh()
		w.SetContent(widget.NewLabel("next"))
	}
	return weak.Make(box)
}

// Overriding a subtree resets the theme caches once, not once per widget in
// it, which cleared them n times for n widgets (#1831).
func TestOverridingASubtreeResetsTheCachesOnce(t *testing.T) {
	test.NewApp()
	objs := make([]core.CanvasObject, 50)
	for i := range objs {
		objs[i] = widget.NewLabel("item")
	}
	box := container.NewVBox(objs...)
	before := cache.ThemeCacheGeneration()
	cache.OverrideTheme(box, test.NewTheme())
	if n := cache.ThemeCacheGeneration() - before; n != 1 {
		t.Errorf("overriding 50 labels reset the theme caches %d times, want 1", n)
	}
}

// What leaves the part of a screen an override applies to leaves the theme,
// and what comes into it takes it, both at once.
func TestAnOverrideAppliesToWhatItHoldsNow(t *testing.T) {
	test.NewApp()
	label := widget.NewLabel("item")
	box := container.NewVBox(label)
	cache.OverrideTheme(box, test.NewTheme())
	scope := cache.WidgetScopeID(box)
	if scope == "" || cache.WidgetScopeID(label) != scope {
		t.Fatalf("the label is not in the box's scope (%q, %q)", cache.WidgetScopeID(label), scope)
	}
	box.Remove(label)
	if got := cache.WidgetScopeID(label); got != "" {
		t.Errorf("the label left the box and is still in scope %q", got)
	}
	if label.Theme() != theme.Current() {
		t.Error("the label left the box and still has its theme")
	}
	box.Add(label)
	if got := cache.WidgetScopeID(label); got != scope {
		t.Errorf("the label came back to the box and is in scope %q, want %q", got, scope)
	}
}

// A canvas can have a theme of its own, for all that is on it now or later,
// pop-ups included. An override inside it wins, and nil takes it back (#2129).
func TestOverrideCanvasTheme(t *testing.T) {
	test.NewTempApp(t)
	app := bellui.CurrentApp().Settings().Theme()
	own, inner := test.NewTheme(), theme.DefaultTheme()
	label, in := widget.NewLabel("on it"), widget.NewLabel("in an override")
	w := test.NewTempWindow(t, container.NewVBox(label, container.NewThemeOverride(in, inner)))
	elsewhere := widget.NewLabel("on another")
	test.NewTempWindow(t, elsewhere)

	cache.OverrideCanvasTheme(w.Canvas(), own)
	assert.Equal(t, own, cache.CanvasTheme(w.Canvas()))
	assert.Equal(t, own, cache.WidgetTheme(label))
	assert.NotEqual(t, own, cache.WidgetTheme(in), "an override inside lost to the canvas's")
	assert.NotEqual(t, own, cache.WidgetTheme(elsewhere), "it reached another canvas")

	popped := widget.NewLabel("popped up")
	widget.NewPopUp(popped, w.Canvas()).Show()
	assert.Equal(t, own, cache.WidgetTheme(popped), "a pop-up has the app's")
	later := widget.NewLabel("later")
	w.SetContent(later)
	assert.Equal(t, own, cache.WidgetTheme(later), "new content has the app's")

	cache.OverrideCanvasTheme(w.Canvas(), nil)
	assert.Nil(t, cache.CanvasTheme(w.Canvas()))
	if th := cache.WidgetTheme(later); th != nil {
		assert.Equal(t, app, th)
	}
}
