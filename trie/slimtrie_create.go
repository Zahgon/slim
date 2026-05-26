package trie

import (
	"reflect"

	"github.com/openacid/slim/encode"
)

// subset of keys: keys[keyStart:keyEnd].
// fromKeyBit specifies what bits to use.
type subset struct {
	keyStart   int32
	keyEnd     int32
	fromKeyBit int32
	level      int32
}

type creator struct {

	// creator status

	// Whether to create a big inner node or normal inner node for next
	// call to addInner().
	//
	// In SlimTrie the first several inner nodes are big, of size 256+1.
	// The following inner nodes are normal, of size 16+1.
	// Big nodes for speeding up query.
	// Normal nodes for reducing memory cost.
	isBig   bool
	bigCnt  int32
	nodeCnt int32

	leafCnt int32

	withLeaves bool

	// options

	option *Opt

	// data

	// len: nr of all nodes

	innerIndexes []int32
	innerBMs     [][]int32
	innerSizes   []int32

	// len: nr of inner nodes

	prefixIndexes  []int32
	prefix4BitLens []uint8
	prefixByteLens []int32
	prefixes       []byte

	// len: nr of leaf nodes = len(nodes) - len(inner_nodes)
	leaves [][]byte

	// leafIndexes[i] is the index of the ith leaf
	leafIndexes []int32

	leafPrefixIndexes []int32
	leafPrefixLens    []int32
	leafPrefixes      []byte
	prefs             map[string]int32

	// stats those affect creating

	innerBMCnt []map[uint64]int32
}

func newCreator(n int, withLeaves bool, opt *Opt) *creator { _ = "STUB: not implemented"; return nil }

// addInner adds an inner node of node id "nid".
func (c *creator) addInner(nid int32, bmindex []int32, bmsize int32, prefixBitFrom, prefixBitTo int32, key string) {
	_ = "STUB: not implemented"
	return
}

// Only index non-big inner node.

func get17bitmap(bmindex []int32) uint64 { _ = "STUB: not implemented"; return 0 }

// setPrefix add prefix information to node "nid".
func (c *creator) setPrefix(nid int32, prefixBitFrom, prefixBitTo int32, key string) {
	_ = "STUB: not implemented"
	return
}

func encStep(step int32) []byte { _ = "STUB: not implemented"; return nil }

func decStep(bs []byte) int32 { _ = "STUB: not implemented"; return 0 }

func (c *creator) setLeafPrefix(nid int32, key string, keyidx int32) {
	_ = "STUB: not implemented"
	return
}

// fmt.Printf("set for node %d %d-th leaf prefix: %q key: %s\n", nid, leafCnt-1, pref, key)

// addLeaf adds the content in []byte of a leaf.
func (c *creator) addLeaf(nid int32, v []byte) { _ = "STUB: not implemented"; return }

// addLeaf adds the index of a leaf.
// The `idx` is the position in the key-value set for building this slim.
func (c *creator) addLeafIndex(nid int32, idx int32) { _ = "STUB: not implemented"; return }

// counterElt stores an at most 17 bit bitmap and how many times it is used.
type counterElt struct {
	bitmap17 uint64
	cnt      int32
}

func sortedBMCounts(bmCounts []map[uint64]int32) [][]counterElt {
	_ = "STUB: not implemented"
	return nil
}

// memIncrOfShortSize calculates how many bits more memory will be used if
// it uses a ShortSize-bit short node.
// Normally the return value is negative, which means memory usage drops.
func memIncrOfShortSize(sorted [][]counterElt, shortSize int32) (int32, int32) {
	_ = "STUB: not implemented"
	return 0, 0
}

// Mem increment by lookup table.

// how many different n-bit bitmap is already used to reduce memory.

// Mem reduction by replace all 17-bit inner with shortSize-bit short

func findMinShortSize(sorted [][]counterElt) (int32, int32) { _ = "STUB: not implemented"; return 0, 0 }

func (c *creator) build() *Slim { _ = "STUB: not implemented"; return nil }

// Mapping most used 17-bit bitmap inner node to short inner node.
//
// SlimTrie tries to replace some most used 17-bit bitmap with a shorter bitmap,
// with the guarantee that the number of "1" does not change, thus the Rank
// operation still work.
//

// convert most used node bitmap to short

// shortIndex is a bitmap indicating which inner node is replaced with a
// short one.

// index by inner index

// If it is empty, do not create NodeTypeBM. Query funcs check this field to
// to determine if it is empty.

// Extend to avoid index out of bound panic.

func (c *creator) buildLeaves(bytesValues [][]byte) *VLenArray {
	_ = "STUB: not implemented"

	// Since 0.5.12
	// when creating, creator only records the value indexes;
	// when unmarshal and rebuild old version < 0.5.10, it appends leaves one by one.
	return nil
}

// Select in used []byte

// maybe an empty slim, e.g., c.leaves is empty, or a slim with leaves filled

// Select the `bytes`s by `indexes`. return the result and total size.
func selectByIndexes(indexes []int32, bytesSlice [][]byte) ([][]byte, int) {
	_ = "STUB: not implemented"
	return nil, 0
}

func newSlim(keys []string, bytesValues [][]byte, opt *Opt) (*Slim, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// single key, it is a leaf

// create an inner node

// create big inner node with 257 bits

// too small, stop creatting big node

// A label is a word with 0, 4 or 8 bits.
// A path is an encoded representation of both the length and the bits.

// Without the bits of label word at parent node

// put keys with the same starting word to queue.

// Find the first key starting with label

// Continue looking for the first key not starting with label

// skip the label word

func encodeValues(n int, values interface{}, e encode.Encoder) [][]byte {
	_ = "STUB: not implemented"
	return nil
}

// newToKeep creates a []bool about which record to keep in slim.
// If DedupValue is true, value[i+1] with the same value with value[i] do not need to keep.
func newToKeep(n int, values [][]byte, opt *Opt) []bool { _ = "STUB: not implemented"; return nil }

// If slim does not store value, it has to store all keys.

func getV(reflectSlice reflect.Value, i int32) interface{} { _ = "STUB: not implemented"; return nil }

// Convert a seq of step to a seq of cumulative values
func stepToPos(steps []int32, shift int32) []int32 { _ = "STUB: not implemented"; return nil }
