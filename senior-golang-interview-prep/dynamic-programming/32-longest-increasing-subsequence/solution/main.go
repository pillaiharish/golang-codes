package main

import (
	"fmt"
	"sort"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(nums []int, cached bool) int {
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var visit func(int, int) int
	visit = func(i, previous int) int {
		if i == len(nums) {
			return 0
		}
		key := [2]int{i, previous}
		if v, ok := memo[key]; ok {
			return v
		}
		v := visit(i+1, previous)
		if previous < 0 || nums[previous] < nums[i] {
			v = maxInt(v, 1+visit(i+1, i))
		}
		if cached {
			memo[key] = v
		}
		return v
	}
	return visit(0, -1)
}
func solveRecursive(nums []int) int { return topDown(nums, false) }
func solveMemo(nums []int) int      { return topDown(nums, true) }
func solveTabulated(nums []int) int {
	dp := make([]int, len(nums))
	best := 0
	for i, x := range nums {
		dp[i] = 1
		for j := 0; j < i; j++ {
			if nums[j] < x {
				dp[i] = maxInt(dp[i], dp[j]+1)
			}
		}
		best = maxInt(best, dp[i])
	}
	return best
}
func solveOptimized(nums []int) int {
	tails := make([]int, 0, len(nums))
	for _, x := range nums {
		i := sort.SearchInts(tails, x)
		if i == len(tails) {
			tails = append(tails, x)
		} else {
			tails[i] = x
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{3, 1, 2, 5}))
	fmt.Printf("Memo: %v\n", solveMemo([]int{3, 1, 2, 5}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{3, 1, 2, 5}))
	fmt.Printf("Optimized: %v\n", solveOptimized([]int{3, 1, 2, 5}))
}
