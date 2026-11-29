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
	var ending func(int) int
	ending = func(i int) int {
		if i == 0 {
			return nums[0]
		}
		if v, ok := memo[i]; ok {
			return v
		}
		v := maxInt(nums[i], ending(i-1)+nums[i])
		if cached {
			memo[i] = v
		}
		return v
	}
	best := nums[0]
	for i := range nums {
		best = maxInt(best, ending(i))
	}
	return best
}
func solveRecursive(nums []int) int { return topDown(nums, false) }
func solveMemo(nums []int) int      { return topDown(nums, true) }
func solveTabulated(nums []int) int {
	dp := make([]int, len(nums))
	dp[0] = nums[0]
	best := dp[0]
	for i := 1; i < len(nums); i++ {
		dp[i] = maxInt(nums[i], dp[i-1]+nums[i])
		best = maxInt(best, dp[i])
	}
	return best
}
func solveOptimized(nums []int) int {
	ending, best := nums[0], nums[0]
	for _, x := range nums[1:] {
		ending = maxInt(x, ending+x)
		best = maxInt(best, ending)
	}
	return best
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{-4, -2, -7}))
	fmt.Printf("Memo: %v\n", solveMemo([]int{-4, -2, -7}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{-4, -2, -7}))
	fmt.Printf("Optimized: %v\n", solveOptimized([]int{-4, -2, -7}))
}
