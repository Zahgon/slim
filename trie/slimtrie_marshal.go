package trie

import (
	"github.com/openacid/slim/array"
)

// Marshal serializes it to byte stream.
//
// Since 0.4.3
func (st *SlimTrie) Marshal() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// Unmarshal a SlimTrie from a byte stream.
//
// Since 0.4.3
func (st *SlimTrie) Unmarshal(buf []byte) error { _ = "STUB: not implemented"; return nil }

// 0.5.10 and 0.5.11 share the same protobuf format:

// ver: "==1.0.0 || <0.5.10"

// backward compatible:

func before000512InnerPrefixTobitstr(st *SlimTrie) { _ = "STUB: not implemented"; return }

// convert control-byte followed by text format to text followed by
// trailing byte format.

func before000512FixLeafSize(st *SlimTrie) {
	_ = "STUB: not implemented"

	// Before d27f7e9 2021-04-29, no fixed size or var-len size are written to Leaves.
	// Only Leaves.Bytes are written.
	// Before this commit, slimtrie only supports fixed-size leaves, and the size of a leaf is decided by st.encoder
	return
}

// PresenceBM is non-nil after d27f7e9 2021-04-29, or it has to be fixed.

// ProtoMessage implements proto.Message
//
// Since 0.4.3
func (st *SlimTrie) ProtoMessage() {
	_ = "STUB: not implemented"

	// Reset implements proto.Message
	//
	// Since 0.4.3
	return
}

func (st *SlimTrie) Reset() { _ = "STUB: not implemented"; return }

func before000510(st *SlimTrie, ver string, ch *array.Array32, steps *array.U16, lvs *array.Array) {
	_ = "STUB: not implemented"
	return
}

func before000510ToNewChildrenArray(st *SlimTrie, ver string, ch *array.Array32, steps *array.U16, lvs *array.Array) {
	_ = "STUB: not implemented"

	// 1.0.0 is the initial version.
	// From 0.5.8 it starts writing version to marshaled data.
	// In 0.5.4 it starts using Bitmap to store Children elements.
	// But 0.5.4 marshals data with version == 1.0.0
	return
}

// rebuild inner

// before 0.5.10 it stores steps only, no prefix

// before 0.5.10 there is no big inner

// it could be an empty slimtrie.

// 16-bit bitmap is same with bmtree bitmap of size =16

// "" is a explicit branch in 0.5.10
// add leaf node: empty string "" path

// before 0.5.10, an inner node could also play as a leaf.
// In 0.5.10, we need to separate them, by adding a
// leaf-only sub node.

func getStepBefore000510(steps *array.U16, nid int32) int32 { _ = "STUB: not implemented"; return 0 }

// From 0.5.10 step does not include the count of the label word.

// From 0.5.10 step is in bit instead of in 4-bit.

// check existence for old un-exntended bitmap
func bmhas(bm []uint64, i int32) bool { _ = "STUB: not implemented"; return false }

func getBM16Child(ch *array.Array32, idx int32) uint64 {
	_ = "STUB: not implemented"

	// There are two format with version 1.0.0:
	// Before 0.5.4 Child elements are in Elts, every elt is uint32:
	// 16 bit bitmap in lower 16 bit. and the rank in upper 16 bit.
	//
	// Since 0.5.4 Child elements are in BMElts, every child is a 16-bit bitmap
	return 0
}

// load from Base.Elts

// load from Base.BMElts

// add leaf bit, thus the size is 17
