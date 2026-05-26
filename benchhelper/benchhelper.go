// Package benchhelper provides utilities for large data set memory or cpu
// benchmark.
package benchhelper

import (
	"os"

	"github.com/openacid/tablewriter"
)

// Allocated returns the in-use heap in bytes.
func Allocated() int64 { _ = "STUB: not implemented"; return 0 }

func NewBytesSlices(eltSize int, n int) [][]byte { _ = "STUB: not implemented"; return nil }

func RandI32SliceBetween(min int32, max int32, factor float64) []int32 {
	_ = "STUB: not implemented"
	return nil
}

func RandSortedStrings(cnt, leng int, from []byte) []string { _ = "STUB: not implemented"; return nil }

func RandByteSlices(cnt, leng int) [][]byte { _ = "STUB: not implemented"; return nil }

func RandString(leng int, from []byte) string { _ = "STUB: not implemented"; return "" }

var letters = []byte("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890")

func RandBytes(leng int, from []byte) []byte { _ = "STUB: not implemented"; return nil }

func newFile(fn string) *os.File { _ = "STUB: not implemented"; return nil }

func NewMDFileTable(fn string) (*os.File, *tablewriter.Table) {
	_ = "STUB: not implemented"
	return nil, nil
}

func NewDataFileTable(fn string) (*os.File, *tablewriter.Table) {
	_ = "STUB: not implemented"
	return nil, nil
}

// WriteTableFiles write a .md file and a .data file
func WriteTableFiles(name string, content interface{}) { _ = "STUB: not implemented"; return }
