package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(nums []int, target int, cached bool) int {
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var visit func(int, int) int
	visit = func(i, total int) int {
		if i == len(nums) {
			if total == target {
				return 1
			}
			return 0
		}
		key := [2]int{i, total}
		if v, ok := memo[key]; ok {
			return v
		}
		v := visit(i+1, total+nums[i]) + visit(i+1, total-nums[i])
		if cached {
			memo[key] = v
		}
		return v
	}
	return visit(0, 0)
}
func subsetTarget(nums []int, target int) int {
	s := 0
	for _, x := range nums {
		s += x
	}
	if target < -s || target > s || (s+target)%2 != 0 {
		return -1
	}
	return (s + target) / 2
}
func solveRecursive(nums []int, target int) int { return topDown(nums, target, false) }
func solveMemo(nums []int, target int) int      { return topDown(nums, target, true) }
func solveTabulated(nums []int, target int) int {
	goal := subsetTarget(nums, target)
	if goal < 0 {
		return 0
	}
	dp := make([][]int, len(nums)+1)
	for i := range dp {
		dp[i] = make([]int, goal+1)
	}
	dp[0][0] = 1
	for i, x := range nums {
		for a := 0; a <= goal; a++ {
			dp[i+1][a] = dp[i][a]
			if a >= x {
				dp[i+1][a] += dp[i][a-x]
			}
		}
	}
	return dp[len(nums)][goal]
}
func solveOptimized(nums []int, target int) int {
	goal := subsetTarget(nums, target)
	if goal < 0 {
		return 0
	}
	dp := make([]int, goal+1)
	dp[0] = 1
	for _, x := range nums {
		for a := goal; a >= x; a-- {
			dp[a] += dp[a-x]
		}
	}
	return dp[goal]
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{0, 1}, 1))
	fmt.Printf("Memo: %v\n", solveMemo([]int{0, 1}, 1))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{0, 1}, 1))
	fmt.Printf("Optimized: %v\n", solveOptimized([]int{0, 1}, 1))
}
