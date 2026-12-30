package widget_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
	"github.com/belluikit/bellui/v2/data/binding"
	"github.com/belluikit/bellui/v2/geo"
	"github.com/belluikit/bellui/v2/layout"
	"github.com/belluikit/bellui/v2/test"
	"github.com/belluikit/bellui/v2/widget"
)

func TestCheck_Binding(t *testing.T) {
	c := widget.NewCheck("", nil)
	c.SetChecked(true)
	assert.True(t, c.Checked())

	val := binding.NewBool()
	c.Bind(val)
	waitForBinding()
	assert.False(t, c.Checked())

	err := val.Set(true)
	assert.NoError(t, err)
	waitForBinding()
	assert.True(t, c.Checked())

	c.SetChecked(false)
	v, err := val.Get()
	assert.NoError(t, err)
	assert.False(t, v)

	c.Unbind()
	waitForBinding()
	assert.False(t, c.Checked())
}

func TestCheck_Layout(t *testing.T) {
	test.NewTempApp(t)

	for name, tt := range map[string]struct {
		text     string
		checked  bool
		disabled bool
	}{
		"checked": {
			text:    "Test",
			checked: true,
		},
		"unchecked": {
			text: "Test",
		},
		"checked_disabled": {
			text:     "Test",
			checked:  true,
			disabled: true,
		},
		"unchecked_disabled": {
			text:     "Test",
			disabled: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			check := bellui.With(widget.NewCheck(tt.text, nil), func(c *widget.Check) {
				c.SetCheckedSilently(tt.checked)
			})
			if tt.disabled {
				check.Disable()
			}

			window := test.NewTempWindow(t, bellui.NewContainer(layout.NewCenterLayout(), check))
			window.Resize(check.MinSize().Max(geo.NewSize(150, 200)))

			test.AssertRendersToMarkup(t, "check/layout_"+name+".xml", window.Canvas())
		})
	}
}

func TestNewCheckWithData(t *testing.T) {
	val := binding.NewBool()
	err := val.Set(true)
	assert.NoError(t, err)

	c := widget.NewCheckWithData("", val)
	waitForBinding()
	assert.True(t, c.Checked())

	c.SetChecked(false)
	v, err := val.Get()
	assert.NoError(t, err)
	assert.False(t, v)
}

func TestCheck_SetText(t *testing.T) {
	check := widget.NewCheck("Test", nil)
	check.SetText("New")

	assert.Equal(t, "New", check.Text())
}

func TestCheck_Tapped(t *testing.T) {
	check := widget.NewCheck("test", nil)
	assert.False(t, check.Checked())

	test.Tap(check)
	assert.True(t, check.Checked())
	test.Tap(check)
	assert.False(t, check.Checked())

	// and test the resetting from partial as well
	check.SetPartial(true)
	test.Tap(check)
	assert.True(t, check.Checked())
	assert.False(t, check.Partial())
	test.Tap(check)
	assert.False(t, check.Checked())
	assert.False(t, check.Partial())
}

func TestCheck_Resize(t *testing.T) {
	check := widget.NewCheck("test", nil)
	check.Resize(geo.NewSize(300, 200))
	min := check.MinSize() // set up min cache
	assert.Less(t, min.Height, check.Size().Height)

	test.TapAt(check, geo.NewPos(10, 100))
	assert.True(t, check.Checked())
	test.TapAt(check, geo.NewPos(10, 100))
	assert.False(t, check.Checked())

	test.TapAt(check, geo.NewPos(10, 10))
	assert.False(t, check.Checked())
}
