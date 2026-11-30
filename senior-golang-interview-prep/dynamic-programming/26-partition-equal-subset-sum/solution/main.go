package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func half(nums []int) int {
	s := 0
	for _, x := range nums {
		s += x
	}
	if s%2 != 0 {
		return -1
	}
	return s / 2
}
func topDown(nums []int, cached bool) bool {
	target := half(nums)
	if target < 0 {
		return false
	}
	var memo map[[2]int]bool
	if cached {
		memo = make(map[[2]int]bool)
	}
	var visit func(int, int) bool
	visit = func(i, left int) bool {
		if left == 0 {
			return true
		}
		if i == len(nums) {
			return false
		}
		key := [2]int{i, left}
		if v, ok := memo[key]; ok {
			return v
		}
		v := visit(i+1, left) || (nums[i] <= left && visit(i+1, left-nums[i]))
		if cached {
			memo[key] = v
		}
		return v
	}
	return visit(0, target)
}
func solveRecursive(nums []int) bool { return topDown(nums, false) }
func solveMemo(nums []int) bool      { return topDown(nums, true) }
func solveTabulated(nums []int) bool {
	target := half(nums)
	if target < 0 {
		return false
	}
	dp := make([][]bool, len(nums)+1)
	for i := range dp {
		dp[i] = make([]bool, target+1)
		dp[i][0] = true
	}
	for i, x := range nums {
		for a := 1; a <= target; a++ {
			dp[i+1][a] = dp[i][a] || (a >= x && dp[i][a-x])
		}
	}
	return dp[len(nums)][target]
}
func solveOptimized(nums []int) bool {
	target := half(nums)
	if target < 0 {
		return false
	}
	dp := make([]bool, target+1)
	dp[0] = true
	for _, x := range nums {
		for a := target; a >= x; a-- {
			dp[a] = dp[a] || dp[a-x]
		}
	}
	return dp[target]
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{1, 2, 3}))
	fmt.Printf("Memo: %v\n", solveMemo([]int{1, 2, 3}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{1, 2, 3}))
	fmt.Printf("Optimized: %v\n", solveOptimized([]int{1, 2, 3}))
}
