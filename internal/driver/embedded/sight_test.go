package embedded_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2"
)

// seenPad is a pad that logs what it is told of its sight.
type seenPad struct{ *pad }

func (p *seenPad) Appeared()    { p.note("appeared", nil) }
func (p *seenPad) Disappeared() { p.note("disappeared", nil) }

// One window shows at a time: an object in another is told when its own takes
// the place (#2165).
func TestNoOSDriver_Sight(t *testing.T) {
	r := newCloseRig(t)
	see := &seenPad{newPad(r.pads[0].fill)}
	see.ExtendBaseWidget(see)
	onScreen := func() bool { return r.Driver.(bellui.OnScreenDriver).IsOnScreen(see) }
	log := func() []string { l := see.log; see.log = nil; return l }
	r.on(func() {
		r.wins[0].SetContent(see)
		assert.False(t, onScreen())
		assert.Empty(t, log(), "in a window that is not the current one")
		r.wins[0].RequestFocus()
		assert.True(t, onScreen())
		assert.Equal(t, []string{"appeared"}, log())
		r.wins[2].RequestFocus()
		assert.False(t, onScreen())
		assert.Equal(t, []string{"disappeared"}, log())
		r.wins[2].Close()
		r.wins[1].Close()
		assert.True(t, onScreen())
		assert.Equal(t, []string{"appeared"}, log())
	})
}
