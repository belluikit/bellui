package audio

import (
	"io"
	"sync"
	"sync/atomic"
	"time"
)

// heldCounter is what the puller asks of oto's player: how many bytes it
// holds, pulled and not yet played, and how many it has not yet been heard,
// those and what it has mixed into the device's queue. An interface so a test
// can stand in a player and hold a pull where oto's goroutine can be
// preempted.
type heldCounter interface {
	BufferedSize() int
	UnplayedSize() int
}

// puller is the reader oto's player pulls from. It reads the ring and records
// each pull, which is what lets the Output say how much has been played.
//
// The position used to be the ring's read count less what the player holds,
// and both halves were wrong at a pull (#878). oto releases its lock while it
// reads from us and adds the bytes to its buffer only after we return, so a
// position read in between counted a chunk the player did not yet hold:
// 150 ms ahead, measured 30 times in 8 s on a loaded Mac, and a test failure
// on macos-15. And when the ring runs dry it pads the pull with silence, which
// the player then holds as if it were audio still to play: at the end of a
// track the position fell back by up to a chunk, and the end was reported
// with 0.2 to 0.3 s of the track still in the player (#882).
//
// So each pull is recorded as how much audio it carried, at the front, and
// how long it was, padding included. Where the player has got to is the total
// pulled less what it holds; the record says how much of that was audio.
type puller struct {
	ring        *RingBuffer
	bytesPerSec int
	now         func() time.Time       // time.Now; a test's clock
	held        atomic.Pointer[player] // nil while there is no player

	mu     sync.Mutex
	seq    uint64 // pulls returned
	pulled int64  // bytes handed to the player, padding included
	audio  int64  // of those, audio from the ring
	recent [pullHistory]pull
	n      int // pulls in recent, newest at recent[(n-1)%pullHistory]

	// The newest pull, until the next: heldAtPull is what the player held
	// while we were filling it, and pulledAt when. Holding more than that,
	// the player has added it, since playing only takes from what it holds.
	// Holding no more, it has not, unless it has since played a whole pull's
	// worth: oto pulls again once it holds less than a chunk, but on a loaded
	// machine it can be late, and it was, playing 160 ms past a pull. So the
	// test is made only for half a pull's playing time after it; within that,
	// oto cannot have played a whole pull even with a device that takes 32 ms
	// at a time, as CoreAudio did. After it the pull counts as added: oto adds
	// it microseconds after we return unless its goroutine is held off for
	// longer than that half.
	pending    bool
	level      levels // the RMS of what is pulled, by window
	pendingLen int
	heldAtPull int
	pulledAt   time.Time

	restored int64 // audio given back to the ring by Seek, until takeRestored

	// mix folds a layered source's frames as they are pulled; nil for one
	// that is not layered (Output.SetLayers). The ring then holds mix.layers
	// bytes for each byte pulled, and every count here is of pulled bytes.
	mix *mixer
}

// pull is one read by the player: where in the pulled bytes it ended, and
// how many bytes of audio it began with; silence filled the rest.
type pull struct {
	end   int64
	audio int
}

// pullHistory is how many pulls are remembered. The player holds at most two
// chunks (it pulls one when it holds less than one), so the bytes it holds lie
// within the last three pulls. What is heard lies further back by the device's
// delay (heard): 150 ms on a phone speaker, past 300 ms over Bluetooth, two or
// three chunks more. 16 is 2.4 s.
const pullHistory = 16

// newPuller reads ring, whose audio plays at bytesPerSec.
func newPuller(ring *RingBuffer, bytesPerSec int) *puller {
	return &puller{ring: ring, bytesPerSec: bytesPerSec, now: time.Now, level: newLevels(bytesPerSec)}
}

// Read is the player's pull, made from oto's reader goroutine. It must not
// take the Output's lock: Player.Seek, which flushPlayer makes holding that
// lock, waits for a pull in flight to finish.
func (p *puller) Read(b []byte) (int, error) {
	held, holding := p.heldNow()

	p.mu.Lock()
	defer p.mu.Unlock()
	n := p.readRing(b)
	p.level.add(p.audio, b[:n])
	p.pulled += int64(len(b))
	p.audio += int64(n)
	p.recent[p.n%pullHistory] = pull{end: p.pulled, audio: n}
	p.n++
	p.seq++
	// This pull is the one pending: the player added the last before it
	// asked for this. With no player, as when a test reads as the device
	// would, a pull is played as soon as it is taken.
	p.pending, p.pendingLen, p.heldAtPull, p.pulledAt = holding, len(b), held, p.now()
	return len(b), nil
}

// readRing reads b from the ring, folding a layered source's frames.
func (p *puller) readRing(b []byte) int {
	if p.mix != nil {
		return p.mix.read(p.ring, b)
	}
	return p.ring.read(b)
}

// ringBytes is how many bytes of the ring n pulled bytes are.
func (p *puller) ringBytes(n int) int {
	if p.mix != nil {
		return n * p.mix.layers
	}
	return n
}

// pulledBytes is how many pulled bytes n bytes of the ring are.
func (p *puller) pulledBytes(n int) int {
	if p.mix != nil {
		return n / p.mix.layers
	}
	return n
}

// Seek is called by Player.Seek, which empties the player, once no pull is in
// flight and before the next: Player.Seek needs its source to be an io.Seeker.
//
// The player held only audio from after the last Rebase's Clear that it
// pulled and has not been heard: the old position played out faded to silence
// first. Dropped, it would be skipped, though counted as played, so the new
// position started late and the position ran ahead by it (#1336). So the ring
// gives it back to be pulled again, and restored says how much, for the
// Output to take off the position.
func (p *puller) Seek(offset int64, whence int) (int64, error) {
	if offset != 0 || whence != io.SeekCurrent {
		return p.ring.Seek(offset, whence)
	}
	n := p.pulledBytes(p.ring.unreadAll())
	p.mu.Lock()
	p.restored += int64(n)
	p.pending = false // a pull in flight was discarded, and the player holds nothing
	p.mu.Unlock()
	return p.ring.Seek(offset, whence)
}

// takeRestored is how much audio Seek has given back to the ring since the
// last call: pulled, so counted, and to be pulled and counted again.
func (p *puller) takeRestored() int64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	n := p.restored
	p.restored = 0
	return n
}

// player is the player the puller asks.
type player struct{ heldCounter }

// heldNow is what the player holds, and whether there is one.
func (p *puller) heldNow() (int, bool) {
	if pl := p.held.Load(); pl != nil {
		return pl.BufferedSize(), true
	}
	return 0, false
}

// queuedNow is what the player holds and the device's delay: the delay the
// platform reports (reportedNow) and the extra delay set (SetExtraDelay), not
// below zero.
func (p *puller) queuedNow() (held, delay int) {
	pl := p.held.Load()
	if pl == nil {
		return 0, 0
	}
	held, delay = reportedNow(pl)
	extra := ExtraDelay().Nanoseconds() * int64(p.bytesPerSec) / int64(time.Second)
	return held, max(0, delay+int(extra))
}

// reportedNow is what pl holds and the delay the platform reports: the bytes
// the player has mixed into the device's queue that are not yet heard,
// UnplayedSize less BufferedSize. Both are read twice over, so the delay is
// not off by a block the device took between the two reads. Where the
// platform does not report what it has played (Windows today), UnplayedSize is
// what the player holds, and the delay is zero.
func reportedNow(pl *player) (held, delay int) {
	for range 4 {
		held = pl.BufferedSize()
		unplayed := pl.UnplayedSize()
		if pl.BufferedSize() == held {
			return held, max(0, unplayed-held)
		}
	}
	return held, 0 // the player is pulling and mixing as fast as it is asked
}

// MaxExtraDelay bounds the extra delay either way. With the platform's own
// delay on top, what is heard must lie within the pulls the puller remembers
// (pullHistory, 2.4 s); further back, the position could not be found.
const MaxExtraDelay = time.Second

// extraDelay is SetExtraDelay's, in nanoseconds.
var extraDelay atomic.Int64

// SetExtraDelay sets a delay added to the one the platform reports, for every
// Output: the process has one audio device. It is clamped to
// ±MaxExtraDelay.
func SetExtraDelay(d time.Duration) {
	extraDelay.Store(int64(min(MaxExtraDelay, max(-MaxExtraDelay, d))))
}

// ExtraDelay is the extra delay set, as clamped.
func ExtraDelay() time.Duration {
	return time.Duration(extraDelay.Load())
}

// setPlayer starts asking h what it holds. Called before the player plays,
// so its first pull already sees it.
func (p *puller) setPlayer(h heldCounter) {
	p.held.Store(&player{h})
}

// heard is how many bytes of audio the listener has heard: what the player
// has played (played) less what of it is still in the device's queue, delay
// bytes of playing, padding included (#1530). delay is that queue.
func (p *puller) heard() (heard int64, delay int) {
	for range 4 {
		p.mu.Lock()
		seq := p.seq
		p.mu.Unlock()
		held, queue := p.queuedNow()
		p.mu.Lock()
		if p.seq != seq {
			p.mu.Unlock()
			continue // a pull returned meanwhile: held may or may not count it
		}
		heard = p.playedAtLocked(p.doneLocked(held) - int64(queue))
		p.mu.Unlock()
		return heard, queue
	}
	// As played does, take the player as holding what it held at the last
	// pull: the position lags rather than leads.
	_, delay = p.queuedNow()
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.playedAtLocked(p.doneLocked(p.heldAtPull+p.pendingLen) - int64(delay)), delay
}

// played is how many bytes of audio the player has played, and how many it
// has pulled.
func (p *puller) played() (played, pulled int64) {
	for range 4 {
		p.mu.Lock()
		seq := p.seq
		p.mu.Unlock()
		held, _ := p.heldNow()
		p.mu.Lock()
		if p.seq != seq {
			p.mu.Unlock()
			continue // a pull returned meanwhile: held may or may not count it
		}
		played = p.playedLocked(held)
		pulled = p.audio
		p.mu.Unlock()
		return played, pulled
	}
	// The player is pulling as fast as it is asked: take it as holding what
	// it held at the last pull, and that pull. That is the position at the
	// pull, which can lag but not lead.
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.playedLocked(p.heldAtPull + p.pendingLen), p.audio
}

// consumed is how many of the pulled bytes, padding included, the player has
// played. It grows only as the device mixes, which is what fadeOut waits for.
func (p *puller) consumed() int64 {
	held, _ := p.heldNow()
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.doneLocked(held)
}

// doneLocked is where in the pulled bytes playing has got to, given what the
// player holds.
func (p *puller) doneLocked(held int) int64 {
	added := p.pulled
	if p.pending && held <= p.heldAtPull && p.now().Sub(p.pulledAt) < p.duration(p.pendingLen)/2 {
		added -= int64(p.pendingLen) // returned to the player, not yet added
	}
	return added - int64(held)
}

func (p *puller) playedLocked(held int) int64 {
	return p.playedAtLocked(p.doneLocked(held))
}

// playedAtLocked is how much of the pulled audio lies before done, a place
// in the pulled bytes, padding included.
func (p *puller) playedAtLocked(done int64) int64 {
	// Walk back from the newest pull, taking off its audio not yet played.
	played := p.audio
	for i := 0; i < min(p.n, pullHistory); i++ {
		pl := p.recent[(p.n-1-i)%pullHistory]
		if done >= pl.end {
			break
		}
		start := pl.end - int64(p.lenOf(i))
		into := max(0, done-start)
		played -= int64(pl.audio) - min(int64(pl.audio), into)
	}
	return max(0, played)
}

// duration is how long n bytes play for.
func (p *puller) duration(n int) time.Duration {
	return time.Duration(int64(n) * int64(time.Second) / int64(p.bytesPerSec))
}

// lenOf is the length of the i-th newest pull.
func (p *puller) lenOf(i int) int {
	pl := p.recent[(p.n-1-i)%pullHistory]
	if i+1 >= min(p.n, pullHistory) {
		if p.n <= pullHistory {
			return int(pl.end) // the first pull started at zero
		}
		return 0 // the one before it is forgotten: count the whole pull as unplayed
	}
	return int(pl.end - p.recent[(p.n-2-i)%pullHistory].end)
}

// reset forgets every pull, for a player that is gone.
func (p *puller) reset() {
	p.held.Store(nil)
	p.mu.Lock()
	defer p.mu.Unlock()
	p.seq++
	p.pulled, p.audio, p.n = 0, 0, 0
	p.pending = false
	p.restored = 0
	p.level.reset()
}
