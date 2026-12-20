//go:build tinygo && xtensa

package all

import (
	"device"
	"runtime/interrupt"
	"runtime/volatile"
	"unsafe"
)

// TinyGo keeps a goroutine's stack in one heap object and, its collector
// being conservative, scans all of it, the words below the stack pointer
// too. A game's Update and Draw go deeper than the menu and leave pointers
// to its images down there, so a closed game stayed in memory under the
// next one: on the badge, after BURI JUMP the heap in use did not go down
// and GOPHER JUMP ran out of memory.
//
// scrubStack clears the unused part of the stack, from just above the
// canary that TinyGo puts at its lowest word to a little below the caller.
// Interrupts are off meanwhile, as a handler's frame would go there.

// stackCanary is TinyGo's (internal/task), as a 32-bit word.
const stackCanary = 0xb83bf575

// searchBytes bounds the search for the canary; stacks are 8 KB here.
const searchBytes = 16 << 10

//go:noinline
func scrubStack() {
	// a1 is the stack pointer. A local's address would not do: TinyGo
	// moves a variable whose address becomes an integer to the heap.
	sp := device.AsmFull("mov {}, a1", nil)
	// Nothing runs below this function while interrupts are off, so the
	// margin only has to clear the stack pointer.
	top := sp - 64
	state := interrupt.Disable()
	bottom := uintptr(0)
	for p := top; p > sp-searchBytes; p -= 4 {
		if *(*uint32)(unsafe.Pointer(p)) == stackCanary {
			bottom = p
			break
		}
	}
	if bottom != 0 {
		for p := bottom + 4; p < top; p += 4 {
			volatile.StoreUint32((*uint32)(unsafe.Pointer(p)), 0)
		}
	}
	interrupt.Restore(state)
}
