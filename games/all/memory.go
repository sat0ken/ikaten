package all

import "runtime"

// logMemory prints, on the serial console of a board, how much of the heap
// is in use after a collection, so that a game that does not fit can be told
// from one that crashes.
func logMemory(event, name string) {
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	println("launcher:", event, name, "heap in use", m.HeapInuse, "free", m.HeapIdle)
}
