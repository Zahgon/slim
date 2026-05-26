package encode

import (
	"encoding/binary"
	"reflect"
)

// defaultEndian is default endian
var defaultEndian = binary.LittleEndian

// TypeEncoder provides encoding for fixed size types.
// Such as int32 or struct { X int32; Y int64; }
//
// "int" is not a fixed size type: int on different platform has different size,
// 4 or 8 bytes.
//
// "[]int32" is not a fixed size type: the data size is also defined by the
// number of elements.
type TypeEncoder struct {
	// Endian defines the byte order to encode a value.
	// By default it is binary.LittleEndian
	Endian binary.ByteOrder
	// Type is the data type to encode.
	Type reflect.Type
	// Size is the encoded size of this type.
	Size int
}

// NewTypeEncoder creates a *TypeEncoder by a value.
// The value "zero" defines what type this Encoder can deal with and must be a
// fixed size type.
func NewTypeEncoder(zero interface{}) (*TypeEncoder, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// NewTypeEncoderEndian creates a *TypeEncoder with a specified byte order.
//
// "endian" could be binary.LittleEndian or binary.BigEndian.
func NewTypeEncoderEndian(zero interface{}, endian binary.ByteOrder) (*TypeEncoder, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// NewTypeEncoderEndianByType creates a *TypeEncoder for specified type and with a specified byte order.
//
// "endian" could be binary.LittleEndian or binary.BigEndian.
func NewTypeEncoderEndianByType(t reflect.Type, endian binary.ByteOrder) (*TypeEncoder, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Encode converts a m.Type value to byte slice.
// If a different type value from the one used with NewTypeEncoder passed in,
// it panics.
func (m *TypeEncoder) Encode(d interface{}) []byte { _ = "STUB: not implemented"; return nil }

// there should not be any error if type is fixed size

// Decode converts byte slice to a pointer to Type value.
// It returns number bytes consumed and an Type value in interface{}.
func (m *TypeEncoder) Decode(b []byte) (int, interface{}) { _ = "STUB: not implemented"; return 0, nil }

// GetSize returns m.Size.
func (m *TypeEncoder) GetSize(d interface{}) int {
	_ = "STUB: not implemented"

	// GetEncodedSize returns m.Size.
	return 0
}

func (m *TypeEncoder) GetEncodedSize(b []byte) int { _ = "STUB: not implemented"; return 0 }
