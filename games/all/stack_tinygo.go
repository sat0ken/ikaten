//go:build tinygo

package all

import "runtime/volatile"

// A game's Update and Draw go deeper than the menu, and leave pointers to
// its images in stack words that later frames reserve but do not write.
// TinyGo's collector is conservative and keeps whatever such a word points
// to, so a closed game could stay in memory under the next one.
// scrubStack clears about 3 KB of the stack below the launcher's Update,
// which holds the frames that can be live when the next game allocates.
func scrubStack() { scrub(12) }

// scrub clears a frame's worth of stack and recurses n-1 times. TinyGo keeps
// only small arrays on the stack, so each frame clears 240 bytes.
//
//go:noinline
func scrub(n int) {
	var words [60]uint32
	for i := range words {
		volatile.StoreUint32(&words[i], 0)
	}
	if n > 1 {
		scrub(n - 1)
	}
}
