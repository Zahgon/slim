// Code generated 'by go generate ./...'; DO NOT EDIT.

package encode

// U16 converts uint16 to slice of 2 bytes and back.
type U16 struct{}

// Encode converts uint16 to slice of 2 bytes.
func (c U16) Encode(d interface{}) []byte { _ = "STUB: not implemented"; return nil }

// Decode converts slice of 2 bytes to uint16.
// It returns number bytes consumed and an uint16.
func (c U16) Decode(b []byte) (int, interface{}) { _ = "STUB: not implemented"; return 0, nil }

// GetSize returns the size in byte after encoding v.
func (c U16) GetSize(d interface{}) int {
	_ = "STUB: not implemented"

	// GetEncodedSize returns 2.
	return 0
}

func (c U16) GetEncodedSize(b []byte) int {
	_ = "STUB: not implemented"

	// U32 converts uint32 to slice of 4 bytes and back.
	return 0
}

type U32 struct{}

// Encode converts uint32 to slice of 4 bytes.
func (c U32) Encode(d interface{}) []byte { _ = "STUB: not implemented"; return nil }

// Decode converts slice of 4 bytes to uint32.
// It returns number bytes consumed and an uint32.
func (c U32) Decode(b []byte) (int, interface{}) { _ = "STUB: not implemented"; return 0, nil }

// GetSize returns the size in byte after encoding v.
func (c U32) GetSize(d interface{}) int {
	_ = "STUB: not implemented"

	// GetEncodedSize returns 4.
	return 0
}

func (c U32) GetEncodedSize(b []byte) int {
	_ = "STUB: not implemented"

	// U64 converts uint64 to slice of 8 bytes and back.
	return 0
}

type U64 struct{}

// Encode converts uint64 to slice of 8 bytes.
func (c U64) Encode(d interface{}) []byte { _ = "STUB: not implemented"; return nil }

// Decode converts slice of 8 bytes to uint64.
// It returns number bytes consumed and an uint64.
func (c U64) Decode(b []byte) (int, interface{}) { _ = "STUB: not implemented"; return 0, nil }

// GetSize returns the size in byte after encoding v.
func (c U64) GetSize(d interface{}) int {
	_ = "STUB: not implemented"

	// GetEncodedSize returns 8.
	return 0
}

func (c U64) GetEncodedSize(b []byte) int {
	_ = "STUB: not implemented"

	// I16 converts int16 to slice of 2 bytes and back.
	return 0
}

type I16 struct{}

// Encode converts int16 to slice of 2 bytes.
func (c I16) Encode(d interface{}) []byte { _ = "STUB: not implemented"; return nil }

// Decode converts slice of 2 bytes to int16.
// It returns number bytes consumed and an int16.
func (c I16) Decode(b []byte) (int, interface{}) { _ = "STUB: not implemented"; return 0, nil }

// GetSize returns the size in byte after encoding v.
func (c I16) GetSize(d interface{}) int {
	_ = "STUB: not implemented"

	// GetEncodedSize returns 2.
	return 0
}

func (c I16) GetEncodedSize(b []byte) int {
	_ = "STUB: not implemented"

	// I32 converts int32 to slice of 4 bytes and back.
	return 0
}

type I32 struct{}

// Encode converts int32 to slice of 4 bytes.
func (c I32) Encode(d interface{}) []byte { _ = "STUB: not implemented"; return nil }

// Decode converts slice of 4 bytes to int32.
// It returns number bytes consumed and an int32.
func (c I32) Decode(b []byte) (int, interface{}) { _ = "STUB: not implemented"; return 0, nil }

// GetSize returns the size in byte after encoding v.
func (c I32) GetSize(d interface{}) int {
	_ = "STUB: not implemented"

	// GetEncodedSize returns 4.
	return 0
}

func (c I32) GetEncodedSize(b []byte) int {
	_ = "STUB: not implemented"

	// I64 converts int64 to slice of 8 bytes and back.
	return 0
}

type I64 struct{}

// Encode converts int64 to slice of 8 bytes.
func (c I64) Encode(d interface{}) []byte { _ = "STUB: not implemented"; return nil }

// Decode converts slice of 8 bytes to int64.
// It returns number bytes consumed and an int64.
func (c I64) Decode(b []byte) (int, interface{}) { _ = "STUB: not implemented"; return 0, nil }

// GetSize returns the size in byte after encoding v.
func (c I64) GetSize(d interface{}) int {
	_ = "STUB: not implemented"

	// GetEncodedSize returns 8.
	return 0
}

func (c I64) GetEncodedSize(b []byte) int { _ = "STUB: not implemented"; return 0 }
