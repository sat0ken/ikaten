//go:build !(tinygo && xtensa)

package all

// The Go collector is precise, and elsewhere TinyGo is left as it is.
func scrubStack() {}
