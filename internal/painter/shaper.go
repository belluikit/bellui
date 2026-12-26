package painter

import (
	"sync"

	"github.com/belluikit/typesetting/font"
	"github.com/belluikit/typesetting/shaping"
)

const (
	// maxIdleShapers bounds the shapers kept for the next text. Text is
	// shaped on the main goroutine, one string at a time, but may be measured
	// on others too.
	maxIdleShapers = 4
	// maxShaperFaces bounds the faces one Shaper keeps its work for.
	maxShaperFaces = 32
)

// Shaper shapes text, keeping what HarfBuzz builds for a font (its lookup
// accelerators and shaping plans) for the next text in that font. Building
// them was over 80% of the allocations of a text seen for the first time
// (#2116).
//
// It gives each face a HarfbuzzShaper of its own. A HarfbuzzShaper looks its
// fonts up by Face.Font and its plans without their variation coordinates, so
// one shared by two weights of a variable font (see weighted) would shape both
// at the weight it saw first.
//
// A Shaper is for one goroutine at a time.
type Shaper struct {
	epoch uint64
	faces map[*font.Face]*shaping.HarfbuzzShaper
}

var _ shaping.Shaper = (*Shaper)(nil)

var idleShapers struct {
	sync.Mutex
	epoch uint64 // counts dropShapers calls
	free  []*Shaper
}

// AcquireShaper returns a Shaper for the caller's sole use until it calls
// Release.
func AcquireShaper() *Shaper {
	idleShapers.Lock()
	defer idleShapers.Unlock()
	if n := len(idleShapers.free); n > 0 {
		s := idleShapers.free[n-1]
		idleShapers.free[n-1] = nil
		idleShapers.free = idleShapers.free[:n-1]
		return s
	}
	return &Shaper{epoch: idleShapers.epoch, faces: map[*font.Face]*shaping.HarfbuzzShaper{}}
}

// Release hands s back for the next text. What it shaped stays valid.
func (s *Shaper) Release() {
	idleShapers.Lock()
	defer idleShapers.Unlock()
	if s.epoch == idleShapers.epoch && len(idleShapers.free) < maxIdleShapers {
		idleShapers.free = append(idleShapers.free, s)
	}
}

// Shape implements shaping.Shaper.
func (s *Shaper) Shape(in shaping.Input) shaping.Output {
	h := s.faces[in.Face]
	if h == nil {
		if len(s.faces) >= maxShaperFaces {
			clear(s.faces)
		}
		h = &shaping.HarfbuzzShaper{}
		s.faces[in.Face] = h
	}
	return h.Shape(in)
}

// dropShapers forgets the idle shapers, and those in use once released. They
// hold their faces, so a font nothing else uses is freed only after this
// (#446, #1066).
func dropShapers() {
	idleShapers.Lock()
	defer idleShapers.Unlock()
	idleShapers.epoch++
	clear(idleShapers.free)
	idleShapers.free = idleShapers.free[:0]
}
