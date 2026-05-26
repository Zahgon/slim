// Package benchmark provides internally used benchmark support
package benchmark

import (
	"github.com/google/btree"
	"github.com/openacid/slim/trie"
)

// Config defines the variable inputs struct in one benchmark.
type Config struct {
	KeyCnt int
	KeyLen int
	ValLen int
}

// SearchResult show the key search result with a constructed data.
// Used to transfer benchmark result currently.
// SearchResult also defines the column titles when output to a chart.
type SearchResult struct {
	KeyCnt                int
	KeyLen                int
	ExistingKeyNsPerOp    int64
	NonexistentKeyNsPerOp int64
}

// GetResult represent the ns/Get() for various key count and several predefined
// key length = 64, 128, 256
type GetResult struct {
	KeyCount int `tw-title:"key-count"`
	K64      int `tw-title:"k=64"`
	K128     int `tw-title:"k=128"`
	K256     int `tw-title:"k=256"`
}

// MSABResult defines the ns/Get() for Map, SlimTrie, Array and Btree.
type MSABResult struct {
	KeyCount int `tw-title:"key-count"`
	Map      int `tw-title:"map"`
	Slim     int `tw-title:"SlimTrie"`
	Array    int `tw-title:"array"`
	Btree    int `tw-title:"Btree"`
}

// FPRResult represent the false positive rate.
type FPRResult struct {
	KeyCount int     `tw-title:"key-count"`
	FPR      float64 `tw-title:"fpr" tw-fmt:"%.3f%%"`
}

// MemResult is a alias of GetResult
type MemResult GetResult

var Rec int32

// BenchGet benchmark the Get().
func BenchGet(keyCounts []int, typ, workload string) []GetResult {
	_ = "STUB: not implemented"
	return nil
}

// GetFPR estimate false positive rate(FPR) for Get.
func GetFPR(keyCounts []int) []FPRResult { _ = "STUB: not implemented"; return nil }

func Mem(keyCounts []int) []MemResult { _ = "STUB: not implemented"; return nil }

func slimtrieMem(keyCnt, keyLen int) int64 { _ = "STUB: not implemented"; return 0 }

func benchGet(setting *GetSetting, typ string, workload string) int {
	_ = "STUB: not implemented"
	return 0
}

func GetMapSlimArrayBtree(keyCounts []int, workload string) []MSABResult {
	_ = "STUB: not implemented"
	return nil
}

var OutputMSAB int32 = 0

func benchGet_map_slim_array_btree(setting *GetSetting, typ string, workload string) map[string]int {
	_ = "STUB: not implemented"
	return nil
}

func sortedArraySearch(keys []string, values []int32, searchKey string) int32 {
	_ = "STUB: not implemented"
	return 0
}

func NewGetSetting(cnt int, keyLen int) *GetSetting { _ = "STUB: not implemented"; return nil }

// make test map

// make test btree

// get search key

// GetSetting defines benchmark data source.
type GetSetting struct {
	Keys   []string
	Values []int32

	AbsentKeys []string

	SlimKV *slimKV
	Map    map[string]int32
	Btree  *btree.BTree

	SearchKey   string
	SearchValue int32
}

type slimKV struct {
	// SlimTrie as an index
	slim *trie.SlimTrie
	// full key-values
	Elts []*KVElt
}

func (s *slimKV) Get(key string) int32 { _ = "STUB: not implemented"; return 0 }

func maxMask(n int) int { _ = "STUB: not implemented"; return 0 }

func newWorkLoad(workload string, n int) []int { _ = "STUB: not implemented"; return nil }

func accessesZipf(n int) []int { _ = "STUB: not implemented"; return nil }

func accessesScan(n int) []int { _ = "STUB: not implemented"; return nil }

// KVElt defines a key-value struct to be used as a value in SlimTrie in test.
type KVElt struct {
	Key string
	Val int32
}

// Less is used to implements google/btree.Item
func (kv *KVElt) Less(than btree.Item) bool { _ = "STUB: not implemented"; return false }

func makeKVElts(srcKeys []string, srcVals []int32) []*KVElt { _ = "STUB: not implemented"; return nil }
