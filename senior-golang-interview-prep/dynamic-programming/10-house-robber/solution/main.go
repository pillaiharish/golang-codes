package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(nums []int, cached bool) int {
	var memo map[int]int
	if cached {
		memo = make(map[int]int)
	}
	var visit func(int) int
	visit = func(i int) int {
		if i >= len(nums) {
			return 0
		}
		if v, ok := memo[i]; ok {
			return v
		}
		v := maxInt(visit(i+1), nums[i]+visit(i+2))
		if cached {
			memo[i] = v
		}
		return v
	}
	return visit(0)
}
func solveRecursive(nums []int) int { return topDown(nums, false) }
func solveMemo(nums []int) int      { return topDown(nums, true) }
func solveTabulated(nums []int) int {
	dp := make([]int, len(nums)+2)
	for i := len(nums) - 1; i >= 0; i-- {
		dp[i] = maxInt(dp[i+1], nums[i]+dp[i+2])
	}
	return dp[0]
}
func solveOptimized(nums []int) int {
	a, b := 0, 0
	for _, x := range nums {
		a, b = b, maxInt(b, a+x)
	}
	return b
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{3, 2, 5, 10, 7}))
	fmt.Printf("Memo: %v\n", solveMemo([]int{3, 2, 5, 10, 7}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{3, 2, 5, 10, 7}))
	fmt.Printf("Optimized: %v\n", solveOptimized([]int{3, 2, 5, 10, 7}))
}
