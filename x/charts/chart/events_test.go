package chart

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/test"

	"github.com/belluikit/bellui/x/charts/v2/interact"
)

// Each event tells the bus, then the handler, then the listeners, and the ones
// taken away no more.
func TestChart_Events(t *testing.T) {
	test.NewTempApp(t)
	c := New(Option{})
	hit := &interact.HitResult{DataIndex: 3}
	window := interact.DataWindow{Start: 0.2, End: 0.6}

	var got []string
	for _, e := range []struct {
		name   string
		bus    interact.EventType
		set    func(on bool)
		add    func() func()
		isSet  func() bool
		invoke func()
	}{
		{
			"Click", interact.EventClick,
			func(on bool) {
				if !on {
					c.SetOnClick(nil)
					return
				}
				c.SetOnClick(func(h interact.HitResult) { assert.Equal(t, *hit, h); got = append(got, "handler") })
			},
			func() func() {
				return c.AddClickListener(func(h interact.HitResult) { assert.Equal(t, *hit, h); got = append(got, "listener") })
			},
			func() bool { return c.OnClick() != nil },
			func() { c.pointClicked(hit) },
		},
		{
			"ZoomChange", interact.EventZoomChange,
			func(on bool) {
				if !on {
					c.SetOnZoomChange(nil)
					return
				}
				c.SetOnZoomChange(func(w interact.DataWindow) { assert.Equal(t, window, w); got = append(got, "handler") })
			},
			func() func() {
				return c.AddZoomChangeListener(func(w interact.DataWindow) { assert.Equal(t, window, w); got = append(got, "listener") })
			},
			func() bool { return c.OnZoomChange() != nil },
			func() { c.emitZoomChange(window) },
		},
		{
			"BrushSelect", interact.EventBrushSelect,
			func(on bool) {
				if !on {
					c.SetOnBrushSelect(nil)
					return
				}
				c.SetOnBrushSelect(func(b interact.BrushSelectEvent) {
					assert.Equal(t, interact.EventBrushSelect, b.Type)
					got = append(got, "handler")
				})
			},
			func() func() {
				return c.AddBrushSelectListener(func(b interact.BrushSelectEvent) {
					assert.Equal(t, interact.EventBrushSelect, b.Type)
					got = append(got, "listener")
				})
			},
			func() bool { return c.OnBrushSelect() != nil },
			func() { c.brushState.Active = true; c.DragEnd() },
		},
	} {
		t.Run(e.name, func(t *testing.T) {
			got = nil
			c.Events().On(e.bus, func(any) { got = append(got, "bus") })
			assert.False(t, e.isSet())
			remove := e.add()
			e.set(true)
			assert.True(t, e.isSet())
			e.invoke()
			assert.Equal(t, []string{"bus", "handler", "listener"}, got)
			got = nil
			remove()
			e.set(false)
			e.invoke()
			assert.Equal(t, []string{"bus"}, got)
		})
	}
}
