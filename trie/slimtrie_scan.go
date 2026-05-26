package trie

import (
	"github.com/openacid/low/bitmap"
)

// NextRaw returns next key-value pair in []byte.
type NextRaw func() ([]byte, []byte)

// WalkFn is used when walking the slimtrie. Takes a
// key and value, returning false if iteration should
// be terminated.
//
// If withValue is false when calling NewIter(), value is always nil.
//
// Since 0.5.11
type WalkFn func(key []byte, value []byte) bool

// ScanFrom iterates key-values in the slimtrie and pass every key-value pair to
// a callback function fn.
//
// The iteration starts from `start`, including the
// starting key if includeStart is true.
// The key and value it passes to fn are temporary slice []byte, i.e., next time calling
// fn, the previously returned slice will be invalid.
//
// If withValue is false, the value passed to fn is always nil.
//
// ScanFrom requires a full slimtrie to work, i.e., created with NewSlimTrie(... Opt{Complete: Bool(true)}).
//
// Since 0.5.11
func (st *SlimTrie) ScanFrom(
	start string, includeStart bool,
	withValue bool, fn WalkFn) {
	_ = "STUB: not implemented"
	return
}

// ScanFromTo is similar to ScanFrom except it accepts an additional ending boundary (end, includeEnd)
//
// Since 0.5.11
func (st *SlimTrie) ScanFromTo(
	start string, includeStart bool,
	end string, includeEnd bool,
	withValue bool, fn WalkFn) {
	_ = "STUB: not implemented"
	return
}

// stop the scanning if it reaches the ending boundary.

// NewIter is a low level scanning API and gives users more control over
// the iteration.
// It scans from the specified key and returns a function `next()` that yields
// next key and value every time it is called.
// The `next()` returns nil after all keys yield.
// The key and value it yields is a temporary slice []byte, i.e., next time calling
// the `next()`, the previously returned slice will be invalid.
//
// NewIter requires a full slimtrie to work, i.e., created with NewSlimTrie(... Opt{Complete: Bool(true)}).
//
// Since 0.5.11
func (st *SlimTrie) NewIter(start string, includeStart bool,
	withValue bool) NextRaw {
	_ = "STUB: not implemented"
	return *new(NextRaw)
}

func (st *SlimTrie) newIter(path []int32, skipFirst, withValue bool) NextRaw {
	_ = "STUB: not implemented"
	return *new(NextRaw)
}

// NOTE: the first time executing next(), the last label will always be overridden.

// SlimTrie is built with only one key.
//
// The walking algo depends on parent node. If there is only one node in a trie, there is no parent node.
// Thus, it is a special case.

// walk to a leaf and fill in the buf

// remove leaf from the stack and walk to next.

// next moves cursor to the next available label and returns the index of the
// entry in stack that has a next entry.
func next(stack []scanStackElt, stackIdx int) int { _ = "STUB: not implemented"; return 0 }

// getGEPath finds the node path in the trie from root to a leaf, that represents a string >= key
// It returns a node path and a bool indicating if the path exactly equals to
// the searching key.
func (st *SlimTrie) getGEPath(key string) ([]int32, bool) {
	_ = "STUB: not implemented"
	return nil, false
}

// the smallest child id ever seen that is greater than key.

// the length of the right side path.

// leaf

// choose the next smallest path

// quick path: leaf has no prefix. qr.wordSize is 0. matches the 0-th bit

// must be a leaf

// discard the exact-match part, choose the next smallest path

// scanStackElt represents the recursion state of a node.
type scanStackElt struct {
	st           *SlimTrie
	nodeId       int32
	firstChildId int32
	ithLabel     int32

	// labelBit is the index of the label in a inner node bitmap
	labelBit int32

	// labelWidth is 0, 4 or 8
	labelWidth int32
	// label is a 0-bit, 4-bit or 8-bit word
	label int32

	// bit range of this inner node.
	bitFrom, bitTo int32
	// If it is a short bitmap, cache it.
	bm uint64

	// The buffer is in form of <prefix><label><prefix><label>... these 3 fields are bit index in the buf.
	prefixStart int32
	prefixEnd   int32
	labelEnd    int32
}

func (v *scanStackElt) init(st *SlimTrie, parentId, childId int32, qr *querySession, bufBitIdx int32) {

	ns := st.inner
	prefStart := bufBitIdx
	prefEnd := prefStart
	if qr.hasInnerPrefix {
		prefEnd = bufBitIdx&(^7) + qr.innerPrefixLen
	}

	// childId = rank_inclusive(globalLabelBitIdx)
	//         = rank_exclusive(qr.from) + ithBit + 1
	// ithBit = childId - 1 - rank_exclusive(qr.from)
	rnk, _ := bitmap.Rank128(ns.Inners.Words, ns.Inners.RankIndex, qr.from)
	firstChildId := rnk + 1

	labelIdx := childId - firstChildId
	// childId=-1 to find the first childId
	if childId == -1 {
		labelIdx = 0
	}

	v.st = st
	v.nodeId = parentId
	v.firstChildId = firstChildId
	v.ithLabel = labelIdx - 1
	v.bitFrom = qr.from
	v.bitTo = qr.to
	v.bm = 0
	v.labelBit = -1
	v.labelWidth = -1
	v.label = -1
	v.prefixStart = prefStart
	v.prefixEnd = prefEnd

	if v.bitTo-v.bitFrom == ns.ShortSize {
		v.bm = qr.bm
	}

	v.nextLabel(labelIdx + 1)
}

func (v *scanStackElt) nextLabelBit(n int32) int32 { _ = "STUB: not implemented"; return 0 }

// move cursor to next label
func (v *scanStackElt) nextLabel(n int32) int32 { _ = "STUB: not implemented"; return 0 }

// update the size and label
func (v *scanStackElt) updateLabel() { _ = "STUB: not implemented"; return }

// short bitmap is alias of 17 bit bitmap

func (v *scanStackElt) appendLabel(buf *[]byte) { _ = "STUB: not implemented"; return }

func (v *scanStackElt) appendInnerPrefix(buf *[]byte, qr *querySession) {
	_ = "STUB: not implemented"
	return
}

func (v *scanStackElt) appendLeafPrefix(buf *[]byte, qr *querySession) {
	_ = "STUB: not implemented"
	return
}
