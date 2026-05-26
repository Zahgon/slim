package encode

// Int converts int to slice of bytes and back.
type Int struct{}

// Encode converts int to slice of bytes.
func (c Int) Encode(d interface{}) []byte { _ = "STUB: not implemented"; return nil }

// Decode converts slice of bytes to int.
// It returns number bytes consumed and an int.
func (c Int) Decode(b []byte) (int, interface{}) { _ = "STUB: not implemented"; return 0, nil }

// GetSize returns native int size in byte after encoding v.
func (c Int) GetSize(d interface{}) int { _ = "STUB: not implemented"; return 0 }

// GetEncodedSize returns native int size.
func (c Int) GetEncodedSize(b []byte) int { _ = "STUB: not implemented"; return 0 }
