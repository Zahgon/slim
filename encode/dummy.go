package encode

// Dummy converts anything to nothing.
type Dummy struct {
	Size int
}

// Encode converts something to empty byte slice.
func (c Dummy) Encode(d interface{}) []byte {
	_ = "STUB: not implemented"

	// Decode always returns nil.
	return nil
}

func (c Dummy) Decode(b []byte) (int, interface{}) {
	_ = "STUB: not implemented"

	// GetSize returns 0.
	return 0, nil
}

func (c Dummy) GetSize(d interface{}) int {
	_ = "STUB: not implemented"

	// GetEncodedSize returns 0.
	return 0
}

func (c Dummy) GetEncodedSize(b []byte) int { _ = "STUB: not implemented"; return 0 }
