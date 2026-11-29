package main

import (
	"fmt"
	"sort"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

type job struct{ start, end, profit int }

func prepare(start, end, profit []int) ([]job, []int) {
	jobs := make([]job, len(start))
	for i := range jobs {
		jobs[i] = job{start[i], end[i], profit[i]}
	}
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].start < jobs[j].start })
	next := make([]int, len(jobs))
	for i := range jobs {
		next[i] = i + 1 + sort.Search(len(jobs)-i-1, func(offset int) bool { return jobs[i+1+offset].start >= jobs[i].end })
	}
	return jobs, next
}
func topDown(start, end, profit []int, cached bool) int {
	jobs, next := prepare(start, end, profit)
	var memo map[int]int
	if cached {
		memo = make(map[int]int)
	}
	var visit func(int) int
	visit = func(i int) int {
		if i == len(jobs) {
			return 0
		}
		if v, ok := memo[i]; ok {
			return v
		}
		v := maxInt(visit(i+1), jobs[i].profit+visit(next[i]))
		if cached {
			memo[i] = v
		}
		return v
	}
	return visit(0)
}
func solveRecursive(start, end, profit []int) int { return topDown(start, end, profit, false) }
func solveMemo(start, end, profit []int) int      { return topDown(start, end, profit, true) }
func solveTabulated(start, end, profit []int) int {
	jobs, next := prepare(start, end, profit)
	dp := make([]int, len(jobs)+1)
	for i := len(jobs) - 1; i >= 0; i-- {
		dp[i] = maxInt(dp[i+1], jobs[i].profit+dp[next[i]])
	}
	return dp[0]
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{1, 2, 3}, []int{2, 4, 5}, []int{20, 50, 30}))
	fmt.Printf("Memo: %v\n", solveMemo([]int{1, 2, 3}, []int{2, 4, 5}, []int{20, 50, 30}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{1, 2, 3}, []int{2, 4, 5}, []int{20, 50, 30}))
}
