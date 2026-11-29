package main

import (
	"fmt"
	"math/big"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(nums []int, target int, cached bool) int {
	var memo map[int]int
	if cached {
		memo = make(map[int]int)
	}
	var visit func(int) int
	visit = func(a int) int {
		if a == 0 {
			return 1
		}
		if v, ok := memo[a]; ok {
			return v
		}
		v := 0
		for _, x := range nums {
			if x <= a {
				v += visit(a - x)
			}
		}
		if cached {
			memo[a] = v
		}
		return v
	}
	return visit(target)
}
func solveRecursive(nums []int, target int) int { return topDown(nums, target, false) }
func solveMemo(nums []int, target int) int      { return topDown(nums, target, true) }
func solveTabulated(nums []int, target int) int {
	dp := make([]big.Int, target+1)
	dp[0].SetInt64(1)
	for a := 1; a <= target; a++ {
		for _, x := range nums {
			if x <= a {
				dp[a].Add(&dp[a], &dp[a-x])
			}
		}
	}
	return int(dp[target].Int64())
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{1, 2}, 3))
	fmt.Printf("Memo: %v\n", solveMemo([]int{1, 2}, 3))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{1, 2}, 3))
}
