package array

import (
	"encoding/binary"

	"github.com/openacid/slim/encode"
)

// endian is the default endian for array
var endian = binary.LittleEndian

// Base is the base of: Array and U16 etc.
//
// Since 0.2.0
type Base struct {
	Array32
	EltEncoder encode.Encoder
}

// Marshal serializes the underlying Array32 to protobuf bytes.
//
// Since 0.5.13
func (a *Base) Marshal() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// Unmarshal deserializes protobuf bytes into the underlying Array32.
//
// Since 0.5.13
func (a *Base) Unmarshal(buf []byte) error { _ = "STUB: not implemented"; return nil }

const (
	bmShift = uint(6) // log₂64
	bmMask  = int32(63)
)

// bmBit calculates bitamp word index and the bit index in the word.
func bmBit(idx int32) (int32, int32) { _ = "STUB: not implemented"; return 0, 0 }

// InitIndex initializes index bitmap for an array.
// Index must be an ascending int32 slice, otherwise, it return
// the ErrIndexNotAscending error
//
// Since 0.2.0
func (a *Base) InitIndex(index []int32) error { _ = "STUB: not implemented"; return nil }

// Be compatible to previous issue:
// Since v0.2.0, Offsets is not exactly the same as bitmap ranks.
// It is 0 for empty bitmap word.
// But bitmap ranks set rank[i*64] to rank[(i-1)*64] for empty word.

// Init initializes an array from the "indexes" and "elts".
// The indexes must be an ascending int32 slice,
// otherwise, return the ErrIndexNotAscending error.
// The "elts" is a slice.
//
// Since 0.2.0
func (a *Base) Init(indexes []int32, elts interface{}) error { _ = "STUB: not implemented"; return nil }

// TODO wrap

// InitElts initialized a.Elts, by encoding elements in to bytes.
//
// Since 0.2.0
func (a *Base) InitElts(elts interface{}, encoder encode.Encoder) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// Get retrieves the value at "idx" and return it.
// If this array has a value at "idx" it returns the value and "true",
// otherwise it returns "nil" and "false".
//
// Since 0.2.0
func (a *Base) Get(idx int32) (interface{}, bool) { _ = "STUB: not implemented"; return nil, false }

// GetBytes retrieves the raw data of value in []byte at "idx" and return it.
//
// # Performance note
//
// Involves 2 memory access:
//
//	a.Bitmaps
//	a.Elts
//
// # Involves 0 alloc
//
// Since 0.2.0
func (a *Base) GetBytes(idx int32, eltsize int) ([]byte, bool) {
	_ = "STUB: not implemented"
	return nil, false
}
