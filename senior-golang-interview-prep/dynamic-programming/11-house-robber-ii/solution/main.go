package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func lineTopDown(nums []int, cached bool) int {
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
func circular(nums []int, line func([]int) int) int {
	if len(nums) == 0 {
		return 0
	}
	if len(nums) == 1 {
		return nums[0]
	}
	return maxInt(line(nums[:len(nums)-1]), line(nums[1:]))
}
func solveRecursive(nums []int) int {
	return circular(nums, func(a []int) int { return lineTopDown(a, false) })
}
func solveMemo(nums []int) int {
	return circular(nums, func(a []int) int { return lineTopDown(a, true) })
}
func solveTabulated(nums []int) int {
	return circular(nums, func(a []int) int {
		dp := make([]int, len(a)+2)
		for i := len(a) - 1; i >= 0; i-- {
			dp[i] = maxInt(dp[i+1], a[i]+dp[i+2])
		}
		return dp[0]
	})
}
func solveOptimized(nums []int) int {
	return circular(nums, func(a []int) int {
		x, y := 0, 0
		for _, v := range a {
			x, y = y, maxInt(y, x+v)
		}
		return y
	})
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{4, 1, 2, 7}))
	fmt.Printf("Memo: %v\n", solveMemo([]int{4, 1, 2, 7}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{4, 1, 2, 7}))
	fmt.Printf("Optimized: %v\n", solveOptimized([]int{4, 1, 2, 7}))
}
