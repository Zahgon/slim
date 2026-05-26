package trie

type querySession struct {
	keyBitLen int32
	key       string

	// The size in bit of a inner node, such as 4-bit or 8-bit.
	wordSize int32

	// Inner node bit range
	from, to int32
	// Extracted bitmap for most-used node
	bm uint64

	// Whether current node is an inner node or leaf node.
	isInner  int32
	ithInner int32

	// Whether an inner node has common prefix.
	// It may stores only length of prefix in prefixBitLen, or exact prefix
	// string in prefix.
	hasInnerPrefix bool
	// Number of bit of a prefix.
	innerPrefixLen int32
	// Prefix string.
	innerPrefix []byte

	ithLeaf       int32
	hasLeafPrefix bool
	leafPrefix    []byte
}

// Get the value of the specified key from SlimTrie.
//
// If the key exist in SlimTrie, it returns the correct value.
// If the key does NOT exist in SlimTrie, it could also return some value.
//
// Because SlimTrie is a "index" but not a "kv-map", it does not stores complete
// info of all keys.
// SlimTrie tell you "WHERE IT POSSIBLY BE", rather than "IT IS JUST THERE".
//
// Since 0.2.0
func (st *SlimTrie) Get(key string) (interface{}, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

// RangeGet look for a range that contains a key in SlimTrie.
//
// A range that contains a key means range-start <= key <= range-end.
//
// It returns the value the range maps to, and a bool indicate if a range is
// found.
//
// A positive return value does not mean the range absolutely exists, which in
// this case, is a "false positive".
//
// Since 0.4.3
func (st *SlimTrie) RangeGet(key string) (interface{}, bool) {
	_ = "STUB: not implemented"
	return nil, false

	// an "equal" match means key is a prefix of either start or end of a range.
}

// TODO eqID must be a leaf if it is not -1

// key is smaller than any range-start or range-end.

// Preceding value is the start of this range.
// It might be a false-positive

// Search for a key in SlimTrie.
//
// It returns values of 3 values:
// The value of greatest key < `key`. It is nil if `key` is the smallest.
// The value of `key`. It is nil if there is not a matching.
// The value of smallest key > `key`. It is nil if `key` is the greatest.
//
// A non-nil return value does not mean the `key` exists.
// An in-existent `key` also could matches partial info stored in SlimTrie.
//
// Since 0.2.0
func (st *SlimTrie) Search(key string) (lVal, eqVal, rVal interface{}) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// GetID looks up for key and return the node id.
// It should only be used to create a user-defined, type specific SlimTrie.
//
// Since 0.5.10
func (st *SlimTrie) GetID(key string) int32 { _ = "STUB: not implemented"; return 0 }

// leaf

// no such branch of label

// must be a leaf
// the key finished and matches the 0-th bit in the bitmap
// In this case, the leaf has no prefix, other with it wont be the 0-th bit.
// And qr.worSize is 0
// Thus there is no need to check LeafPrefix.
// TODO test and optimize this

// eqID must not be -1

func (st *SlimTrie) cmpLeafPrefix(tail string, qr *querySession) int32 {
	_ = "STUB: not implemented"
	return 0
}

// searchID searches for key and returns 3 leaf node id:
//
// The id of greatest key < `key`. It is -1 if `key` is the smallest.
// The id of `key`. It is -1 if there is not a matching.
// The id of smallest key > `key`. It is -1 if `key` is the greatest.
func (st *SlimTrie) searchID(key string) (lID, eqID, rID int32) {
	_ = "STUB: not implemented"
	return 0, 0, 0
}

// leaf

// If branch bit is set, chID is the child node id, otherwise it is the left child id.

// left most and right most child from this node

// TODO leftChild should not be greater than rightMost?

// must be a leaf

// if i == l the leaf does not have leaf prefix

func (st *SlimTrie) leftMost(idx int32, path *[]int32) int32 { _ = "STUB: not implemented"; return 0 }

// follow the first child

func (st *SlimTrie) rightMost(idx int32) int32 { _ = "STUB: not implemented"; return 0 }

// index out of range with this:
// r0, _ := bitmap.Rank128(ns.Inners.Words, ns.Inners.RankIndex, n.to)
// idx = r0

func (st *SlimTrie) getLeafPrefix(nodeid int32, qr *querySession) {
	_ = "STUB: not implemented"
	return
}

func (st *SlimTrie) getNode(nodeId int32, qr *querySession) { _ = "STUB: not implemented"; return }

// if this is a short node

// if this node has prefix

// stored actual prefix of a node.

// getLabelIdxOfKey returns the index of label of an inner node a key pointing to.
func (st *SlimTrie) getLabelIdxOfKey(qr *querySession, keyBitIdx int32) int32 {
	_ = "STUB: not implemented"
	return 0
}

// getLeftChildID returns the node id of the child on the left to the node current label pointing to,
// and if the current label bit is set.
// the left-child-id is the rank upto the ithBit(exclude),
//
// The child node id == NO. nodes before it == NO. "1" before the ithBit plus 1.
// Because every node has a "1" pointing to it except the root node.
//
//	        ithBit
//	        v
//	   010011
//	A   B  C
func (st *SlimTrie) getLeftChildID(qr *querySession, keyBitIdx int32) (int32, int32) {
	_ = "STUB: not implemented"
	return 0, 0
}

// the second return value being 0 indicates it is a leaf
func (st *SlimTrie) getLeafIndex(nodeid int32) (int32, int32) {
	_ = "STUB: not implemented"
	return 0, 0
}

func (st *SlimTrie) getLeaf(nodeid int32) interface{} { _ = "STUB: not implemented"; return nil }

func (st *SlimTrie) getIthLeaf(ith int32) interface{} { _ = "STUB: not implemented"; return nil }

func (st *SlimTrie) getIthLeafBytes(ith int32) []byte { _ = "STUB: not implemented"; return nil }

// TODO use FixedSize or bitmap for var-len leaves
// TODO it is possible there is a absent leaf

func (st *SlimTrie) getLabels(qr *querySession) []uint64 { _ = "STUB: not implemented"; return nil }

// getInnerBM retrieves the inner node bitmap cached by a querySession, and the size of bitmap.
func (st *SlimTrie) getInnerBM(qr *querySession) ([]uint64, int32) {
	_ = "STUB: not implemented"
	return nil, 0
}

// normal or big inner node
