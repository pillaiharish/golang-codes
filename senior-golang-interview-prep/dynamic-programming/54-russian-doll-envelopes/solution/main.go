package main

import (
	"fmt"
	"sort"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func ordered(envelopes [][]int) [][]int {
	out := append([][]int(nil), envelopes...)
	sort.Slice(out, func(i, j int) bool {
		if out[i][0] == out[j][0] {
			return out[i][1] > out[j][1]
		}
		return out[i][0] < out[j][0]
	})
	return out
}
func topDown(envelopes [][]int, cached bool) int {
	items := ordered(envelopes)
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var visit func(int, int) int
	visit = func(i, previous int) int {
		if i == len(items) {
			return 0
		}
		key := [2]int{i, previous}
		if v, ok := memo[key]; ok {
			return v
		}
		v := visit(i+1, previous)
		if previous < 0 || (items[previous][0] < items[i][0] && items[previous][1] < items[i][1]) {
			v = maxInt(v, 1+visit(i+1, i))
		}
		if cached {
			memo[key] = v
		}
		return v
	}
	return visit(0, -1)
}
func solveRecursive(envelopes [][]int) int { return topDown(envelopes, false) }
func solveMemo(envelopes [][]int) int      { return topDown(envelopes, true) }
func solveTabulated(envelopes [][]int) int {
	items := ordered(envelopes)
	dp := make([]int, len(items))
	best := 0
	for i := range items {
		dp[i] = 1
		for j := 0; j < i; j++ {
			if items[j][0] < items[i][0] && items[j][1] < items[i][1] {
				dp[i] = maxInt(dp[i], dp[j]+1)
			}
		}
		best = maxInt(best, dp[i])
	}
	return best
}
func solveOptimized(envelopes [][]int) int {
	items := ordered(envelopes)
	tails := []int{}
	for _, item := range items {
		i := sort.SearchInts(tails, item[1])
		if i == len(tails) {
			tails = append(tails, item[1])
		} else {
			tails[i] = item[1]
		}
	}
	return len(tails)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func main() {
	fmt.Printf("Recursive: %v\n", solveRecursive([][]int{{2, 3}, {2, 4}, {3, 5}}))
	fmt.Printf("Memo: %v\n", solveMemo([][]int{{2, 3}, {2, 4}, {3, 5}}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([][]int{{2, 3}, {2, 4}, {3, 5}}))
	fmt.Printf("Optimized: %v\n", solveOptimized([][]int{{2, 3}, {2, 4}, {3, 5}}))
}
