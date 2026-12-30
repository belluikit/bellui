package app

import (
	"slices"

	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/touch"
)

// touchSlots gives each iOS touch that is down a small id that stays the same
// for as long as the touch does. UIKit identifies a touch by its UITouch
// pointer; the position in the array is the id, the value the pointer, and 0
// a free slot. It is widely reported that the iPhone can handle up to 5
// simultaneous touches, the iPad 11.
//
// Every slot used to be cleared when any touch ended (fyne-io/fyne#2407, which
// panicked "out of touchIDs" when UIKit never reported some ends). That gave a
// finger still down a new id on its next event, so it arrived as a touch that
// had never gone down and could pan or tap (#392). Now only the ended touch's
// slot is freed. The slot of a touch whose end was never reported is reclaimed
// when touches next begin: UIKit then lists every touch still down, and a slot
// whose touch is not among them is stale (#426). A touch still down keeps its
// id however full the table gets.
//
// A reclaimed id is reported as a cancel. The driver and the canvas still hold
// that touch as down (a contact a pinch can pair with, a window it routes to),
// and only an end or a cancel lets them forget it.
type touchSlots [11]uintptr

// begin frees every slot whose touch is not in live, the touches that are
// still down, and returns a cancel for each id it frees. The iOS side calls it
// once per touchesBegan, before any of the new touches is given an id, with
// the event's allTouches less the touches that are beginning: a held touch
// missing from that set has ended without UIKit reporting it. Freeing per
// touch instead gave two fingers that landed in the same event the same id
// (#392). With no other touch down, live is empty and every slot is freed.
func (s *touchSlots) begin(live []uintptr) []touch.Event {
	var lost []touch.Event
	for i, v := range s {
		if v != 0 && !slices.Contains(live, v) {
			lost = append(lost, touch.Event{Sequence: touch.Sequence(i), Type: touch.TypeCancel})
			s[i] = 0
		}
	}
	return lost
}

// events returns what to deliver for an event of type t on the touch ptr at
// (x, y), precise if it is a pointer's or the Pencil's: the event under the
// touch's id, or nothing. An ended or cancelled touch's slot is freed.
//
// Nothing is delivered for a touch the table does not hold, unless it is
// beginning: its begin was dropped, and giving its move or end an id would
// send a touch that never went down (#426). A touch that begins when every
// slot holds a touch still down is dropped too, rather than renumbering one
// of them; begin has already freed every slot whose touch is gone.
func (s *touchSlots) events(ptr uintptr, t touch.Type, x, y float32, precise bool) []touch.Event {
	id := s.find(ptr)
	if id < 0 {
		if t != touch.TypeBegin {
			return nil
		}
		id = s.find(0)
		if id < 0 {
			return nil
		}
		s[id] = ptr
	}

	if t == touch.TypeEnd || t == touch.TypeCancel {
		s[id] = 0
	}
	return []touch.Event{{X: x, Y: y, Sequence: touch.Sequence(id), Type: t, Precise: precise}}
}

func (s *touchSlots) find(ptr uintptr) int {
	for i, v := range s {
		if v == ptr {
			return i
		}
	}
	return -1
}
