package encode

// Bytes converts a byte slice into fixed length slice.
// Result slice length is defined by Bytes.Size .
type Bytes struct {
	Size int
}

// Encode converts byte slice to byte slice.
func (c Bytes) Encode(d interface{}) []byte {
	_ = "STUB: not implemented"

	// Decode copies fixed length slice out of source byte slice.
	// The returned bytes are NOT copied.
	return nil
}

func (c Bytes) Decode(b []byte) (int, interface{}) { _ = "STUB: not implemented"; return 0, nil }

// GetSize returns the length: c.Size.
func (c Bytes) GetSize(d interface{}) int {
	_ = "STUB: not implemented"

	// GetEncodedSize returns c.Size
	return 0
}

func (c Bytes) GetEncodedSize(b []byte) int { _ = "STUB: not implemented"; return 0 }
