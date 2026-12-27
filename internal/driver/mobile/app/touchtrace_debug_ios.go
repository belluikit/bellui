//go:build darwin && ios && touchdebug

package app

import (
	"log"

	"github.com/belluikit/bellui/v2/internal/driver/mobile/event/touch"
)

// A device check for the touch-id table (#426), built only with -tags
// touchdebug; hack/multitouchprobe is its probe. It logs every touchesBegan's
// live set (the touches UIKit still holds as down, less the ones beginning)
// and the ids that cancelled, and the id each touch event went out under.
//
// It also forces the case it checks: a touch that ends or is cancelled less
// than lostEndZone pixels from the left edge has its end dropped before the
// table sees it, as if UIKit had never reported it. Its slot is then stale.

const lostEndZone = 300 // pixels; the probe paints the strip

func traceBegin(live []uintptr, lost []touch.Event) {
	held := 0
	for _, v := range touchIDs {
		if v != 0 {
			held++
		}
	}
	ids := make([]int, len(lost))
	for i, e := range lost {
		ids[i] = int(e.Sequence)
	}
	log.Printf("touchdbg begin live=%d held-after=%d cancelled=%v", len(live), held, ids)
}

func traceTouch(ptr uintptr, t touch.Type, events []touch.Event) {
	if len(events) == 0 {
		log.Printf("touchdbg %v ptr=%x dropped (not in the table)", t, ptr)
		return
	}
	e := events[0]
	log.Printf("touchdbg %v ptr=%x id=%d x=%.0f y=%.0f", t, ptr, e.Sequence, e.X, e.Y)
}

func dropTouch(ptr uintptr, t touch.Type, x float32) bool {
	if (t == touch.TypeEnd || t == touch.TypeCancel) && x < lostEndZone {
		log.Printf("touchdbg %v dropped id=%d ptr=%x x=%.0f (lost-end zone)", t, touchIDs.find(ptr), ptr, x)
		return true
	}
	return false
}
