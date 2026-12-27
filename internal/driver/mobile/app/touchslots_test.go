package app

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/touch"
)

// id delivers an event on the touch ptr and returns the id it went out under,
// failing if the table had to reclaim anything to make room.
func (s *touchSlots) id(t *testing.T, ptr uintptr, typ touch.Type) int {
	t.Helper()
	out := s.events(ptr, typ, 0, 0, false)
	if !assert.Len(t, out, 1, "no id was reclaimed") {
		return -1
	}
	return int(out[0].Sequence)
}

// A finger still down keeps its id when another lifts (#392). Clearing every
// slot on any end gave it a new id, so it arrived as a touch that had never
// gone down and could pan or tap.
func TestTouchSlots_SurvivingTouchKeepsItsID(t *testing.T) {
	var s touchSlots
	const a, b, c = 0xa0, 0xb0, 0xc0
	assert.Equal(t, 0, s.id(t, a, touch.TypeBegin))
	assert.Equal(t, 1, s.id(t, b, touch.TypeBegin))

	assert.Equal(t, 0, s.id(t, a, touch.TypeEnd), "A lifts")
	assert.Equal(t, 1, s.id(t, b, touch.TypeMove), "B keeps its id")
	assert.Equal(t, 0, s.id(t, c, touch.TypeBegin), "a new finger takes the freed slot")
	assert.Equal(t, 1, s.id(t, b, touch.TypeCancel), "a cancelled touch frees its slot too")
	assert.Equal(t, 1, s.find(0), "B's slot is free again")
}

// The event itself keeps its type and position.
func TestTouchSlots_EventCarriesTypeAndPosition(t *testing.T) {
	var s touchSlots
	assert.Equal(t, []touch.Event{{X: 3, Y: 4, Sequence: 0, Type: touch.TypeBegin}},
		s.events(0xa0, touch.TypeBegin, 3, 4, false))
}

// A touch whose end UIKit never reported must not hold its slot forever: that
// was fyne-io/fyne#2407's "out of touchIDs" panic.
func TestTouchSlots_LostEndsAreReclaimed(t *testing.T) {
	var s touchSlots
	s.id(t, 0xa0, touch.TypeBegin) // its end is never reported

	s.begin(nil) // the next gesture starts with no finger down
	assert.Equal(t, 0, s.id(t, 0xb0, touch.TypeBegin), "the leftover slot was freed")
}

// A reclaimed id is cancelled, so the driver and canvas forget the touch they
// still hold as down. Without it, a stale contact stays counted, and the next
// one-finger drag pairs with it into a pinch around a finger that is gone.
func TestTouchSlots_ReclaimedIDsAreCancelled(t *testing.T) {
	var s touchSlots
	assert.Empty(t, s.begin(nil), "nothing held, nothing cancelled")

	s.id(t, 0xa0, touch.TypeBegin)
	s.id(t, 0xb0, touch.TypeBegin)
	s.id(t, 0xc0, touch.TypeBegin)
	s.id(t, 0xa0, touch.TypeEnd) // only A's end is reported

	assert.Equal(t, []touch.Event{
		{Sequence: 1, Type: touch.TypeCancel},
		{Sequence: 2, Type: touch.TypeCancel},
	}, s.begin(nil), "B and C were lost")
}

// A touch whose end was lost is cancelled as soon as another finger lands,
// even while a third finger is still down (#417, #426). It used to be freed
// only when a gesture started from no fingers at all, so a drag whose release
// was lost held the screen until every finger had lifted.
func TestTouchSlots_LostTouchCancelledWhileOthersAreDown(t *testing.T) {
	var s touchSlots
	s.id(t, 0xa0, touch.TypeBegin) // drags, then its end is lost
	s.id(t, 0xb0, touch.TypeBegin) // resting, still down
	assert.Equal(t, []touch.Event{{Sequence: 0, Type: touch.TypeCancel}}, s.begin([]uintptr{0xb0}))
	assert.Equal(t, 0, s.id(t, 0xc0, touch.TypeBegin), "the new finger takes the freed id")
	assert.Equal(t, 1, s.id(t, 0xb0, touch.TypeMove), "the resting finger keeps its id")
}

// A full table frees only the slots whose touches are gone; the touches still
// down keep their ids (#426). It used to reclaim all 11, so every finger still
// down came back under a new id, as a touch that had never gone down.
func TestTouchSlots_FullTableKeepsLiveTouches(t *testing.T) {
	var s touchSlots
	var live []uintptr
	for i := range len(s) {
		ptr := uintptr(0x100 + i)
		s.id(t, ptr, touch.TypeBegin)
		if i%2 == 0 { // the odd ones end without UIKit saying so
			live = append(live, ptr)
		}
	}
	assert.Equal(t, -1, s.find(0), "every slot is taken")

	lost := s.begin(live) // a twelfth finger lands
	assert.Len(t, lost, len(s)/2, "a cancel per touch that is gone")
	for _, e := range lost {
		assert.Equal(t, touch.TypeCancel, e.Type)
		assert.Equal(t, 1, int(e.Sequence)%2, "only the odd slots were stale")
	}
	assert.Equal(t, 1, s.id(t, 0xffff, touch.TypeBegin), "it takes the first freed slot")
	for i, ptr := range live {
		assert.Equal(t, 2*i, s.id(t, ptr, touch.TypeMove), "a touch still down keeps its id")
	}
}

// A touch that begins while every slot holds a touch still down is dropped,
// and so is everything after it: renumbering one of the others would hand its
// next event to a touch that never went down.
func TestTouchSlots_FullOfLiveTouchesDropsTheNewOne(t *testing.T) {
	var s touchSlots
	var live []uintptr
	for i := range len(s) {
		live = append(live, uintptr(0x100+i))
		s.id(t, live[i], touch.TypeBegin)
	}
	assert.Empty(t, s.begin(live), "nothing is stale")
	assert.Empty(t, s.events(0xffff, touch.TypeBegin, 0, 0, false))
	assert.Empty(t, s.events(0xffff, touch.TypeMove, 0, 0, false))
	assert.Empty(t, s.events(0xffff, touch.TypeEnd, 0, 0, false))
	for i, ptr := range live {
		assert.Equal(t, i, s.id(t, ptr, touch.TypeMove), "the others keep their ids")
	}
}

// A move or end for a touch the table does not hold is dropped (#426). It
// used to be given a slot, so it went out as a move or end for an id that
// never went down, and with a full table it reclaimed every live slot first.
func TestTouchSlots_UnknownTouchIsDropped(t *testing.T) {
	var s touchSlots
	s.id(t, 0xa0, touch.TypeBegin)
	for _, typ := range []touch.Type{touch.TypeMove, touch.TypeEnd, touch.TypeCancel} {
		assert.Empty(t, s.events(0xb0, typ, 0, 0, false), "type %v", typ)
	}
	assert.Equal(t, 1, s.find(0), "no slot was taken")
	assert.Equal(t, 0, s.id(t, 0xa0, touch.TypeMove), "A is untouched")
}

// A new touch whose UITouch sits at the address a lost touch used is a new
// touch: it begins, so it is not in the live set, and its stale slot is
// cancelled before it gets an id.
func TestTouchSlots_ReusedAddressIsANewTouch(t *testing.T) {
	var s touchSlots
	s.id(t, 0xa0, touch.TypeBegin) // lost
	s.id(t, 0xb0, touch.TypeBegin) // still down
	assert.Equal(t, []touch.Event{{Sequence: 0, Type: touch.TypeCancel}}, s.begin([]uintptr{0xb0}))
	assert.Equal(t, 0, s.id(t, 0xa0, touch.TypeBegin))
}

// Two fingers that land in the same event get different ids. Measured on an
// iPad: the free-stale-slots step ran per touch, so the second finger's begin
// freed the first finger's slot, both were id 0, and the first finger came
// back as id 1 with a 539 px jump (#392).
func TestTouchSlots_TwoFingersLandingTogether(t *testing.T) {
	var s touchSlots
	s.begin(nil) // once for the event, as darwin_ios.m does
	a := s.id(t, 0xa0, touch.TypeBegin)
	b := s.id(t, 0xb0, touch.TypeBegin)
	assert.NotEqual(t, a, b)
	assert.Equal(t, a, s.id(t, 0xa0, touch.TypeMove), "A keeps its id")
	assert.Equal(t, b, s.id(t, 0xb0, touch.TypeMove), "B keeps its id")
}

// A pointer's or the Pencil's touch says so on its event (#1532), so the
// driver does not shift it as it shifts a finger's.
func TestTouchSlots_EventCarriesPrecise(t *testing.T) {
	var s touchSlots
	out := s.events(0xa0, touch.TypeBegin, 3, 4, true)
	assert.Equal(t, []touch.Event{{X: 3, Y: 4, Sequence: 0, Type: touch.TypeBegin, Precise: true}}, out)
	out = s.events(0xb0, touch.TypeBegin, 3, 4, false)
	assert.False(t, out[0].Precise)
}
