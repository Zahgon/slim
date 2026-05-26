// This app runs trie search benchmark.
// Without `go test -bench`, this app show the benchmark result with a chart, which shows a
// better view and is more convenient to compare the cost change with key length and key count.

package main

import (
	"github.com/openacid/slim/benchhelper"
)

var (
	// different key counts for benchmark.
	keyCounts = []int{
		1000,
		10 * 1000,
		100 * 1000,
		1000 * 1000,
	}
)

var flg *benchhelper.ReportCmdFlag

func main() {
	flg = benchhelper.InitCmdFlag()

	for _, workload := range []string{
		"zipf", "scan",
	} {
		getPresent(workload)
		getAbsent(workload)
		getMapSlimArrayBtree(workload)

	}
	memOverhead()
	fprGet()
}

func getPresent(workload string) { _ = "STUB: not implemented"; return }

func getAbsent(workload string) { _ = "STUB: not implemented"; return }

func getMapSlimArrayBtree(workload string) { _ = "STUB: not implemented"; return }

func memOverhead() { _ = "STUB: not implemented"; return }

func fprGet() { _ = "STUB: not implemented"; return }
