package storeio

import "unsafe"

// epochSlotHint derives a goroutine-affine starting slot from the stack
// address of its own frame. Distribution, not stability, is what matters: two
// goroutines with distinct stacks probe different first slots, and a stale
// hint after stack growth merely shifts the probe start.
func epochSlotHint() uint32 {
	var marker byte
	address := uintptr(unsafe.Pointer(&marker))
	return uint32(((uint64(address) >> 4) * 0x9e3779b97f4a7c15) >> 32)
}
