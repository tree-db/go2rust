package layout

import "unsafe"

var (
	// Keep the public counter documented.
	_, Count int
	// Check the word size.
	_ [8 - unsafe.Sizeof(uint64(0))]byte
	// Check both directions.
	_ [unsafe.Sizeof(uint64(0)) - 8]byte
)
