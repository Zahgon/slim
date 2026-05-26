package encode

// I8 converts int8 to slice of 1 byte and back.
type I8 struct{}

// Encode converts int8 to slice of 1 byte.
func (c I8) Encode(d interface{}) []byte { _ = "STUB: not implemented"; return nil }

// Decode converts slice of 1 byte to int8.
// It returns number bytes consumed and an int8.
func (c I8) Decode(b []byte) (int, interface{}) {
	_ = "STUB: not implemented"
	return 0,

		// GetSize returns the size in byte after encoding v.
		nil
}

func (c I8) GetSize(d interface{}) int {
	_ = "STUB: not implemented"

	// GetEncodedSize returns 2.
	return 0
}

func (c I8) GetEncodedSize(b []byte) int { _ = "STUB: not implemented"; return 0 }
