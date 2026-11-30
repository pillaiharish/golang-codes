package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

type bounds struct{ lo, hi int }

func extend(old bounds, x int) bounds {
	return bounds{minInt(x, minInt(x*old.lo, x*old.hi)), maxInt(x, maxInt(x*old.lo, x*old.hi))}
}
func topDown(nums []int, cached bool) int {
	var memo map[int]bounds
	if cached {
		memo = make(map[int]bounds)
	}
	var ending func(int) bounds
	ending = func(i int) bounds {
		if i == 0 {
			return bounds{nums[0], nums[0]}
		}
		if v, ok := memo[i]; ok {
			return v
		}
		v := extend(ending(i-1), nums[i])
		if cached {
			memo[i] = v
		}
		return v
	}
	best := nums[0]
	for i := range nums {
		best = maxInt(best, ending(i).hi)
	}
	return best
}
func solveRecursive(nums []int) int { return topDown(nums, false) }
func solveMemo(nums []int) int      { return topDown(nums, true) }
func solveTabulated(nums []int) int {
	dp := make([]bounds, len(nums))
	dp[0] = bounds{nums[0], nums[0]}
	best := nums[0]
	for i := 1; i < len(nums); i++ {
		dp[i] = extend(dp[i-1], nums[i])
		best = maxInt(best, dp[i].hi)
	}
	return best
}
func solveOptimized(nums []int) int {
	state := bounds{nums[0], nums[0]}
	best := nums[0]
	for _, x := range nums[1:] {
		state = extend(state, x)
		best = maxInt(best, state.hi)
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{-2, 3, -4}))
	fmt.Printf("Memo: %v\n", solveMemo([]int{-2, 3, -4}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{-2, 3, -4}))
	fmt.Printf("Optimized: %v\n", solveOptimized([]int{-2, 3, -4}))
}
