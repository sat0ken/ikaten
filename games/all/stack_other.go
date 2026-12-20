//go:build !tinygo

package all

// The Go collector is precise, so stale stack words keep nothing alive.
func scrubStack() {}
