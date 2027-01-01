//go:build ikaten_benchmark

package burinet

import "time"

// Sections of Draw, timed in benchmark builds: the tiles, the things in the
// bay, the board and the panel.
var (
	sectionStart time.Time
	sectionTimes [4]time.Duration
)

// mark ends section i-1 and starts section i.
func mark(i int) {
	now := time.Now()
	if i > 0 {
		sectionTimes[i-1] += now.Sub(sectionStart)
	}
	sectionStart = now
}

// SectionTimes returns the time spent in each section of Draw since it was
// last called.
func SectionTimes() [4]time.Duration {
	t := sectionTimes
	sectionTimes = [4]time.Duration{}
	return t
}
