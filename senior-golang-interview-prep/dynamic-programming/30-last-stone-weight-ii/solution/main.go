package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func total(stones []int) int {
	s := 0
	for _, x := range stones {
		s += x
	}
	return s
}
func topDown(stones []int, cached bool) int {
	s := total(stones)
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var visit func(int, int) int
	visit = func(i, left int) int {
		if i == len(stones) {
			return 0
		}
		key := [2]int{i, left}
		if v, ok := memo[key]; ok {
			return v
		}
		v := visit(i+1, left)
		if stones[i] <= left {
			v = maxInt(v, stones[i]+visit(i+1, left-stones[i]))
		}
		if cached {
			memo[key] = v
		}
		return v
	}
	return s - 2*visit(0, s/2)
}
func solveRecursive(stones []int) int { return topDown(stones, false) }
func solveMemo(stones []int) int      { return topDown(stones, true) }
func solveTabulated(stones []int) int {
	s := total(stones)
	target := s / 2
	dp := make([][]int, len(stones)+1)
	for i := range dp {
		dp[i] = make([]int, target+1)
	}
	for i, x := range stones {
		for a := 0; a <= target; a++ {
			dp[i+1][a] = dp[i][a]
			if x <= a {
				dp[i+1][a] = maxInt(dp[i+1][a], x+dp[i][a-x])
			}
		}
	}
	return s - 2*dp[len(stones)][target]
}
func solveOptimized(stones []int) int {
	s := total(stones)
	target := s / 2
	dp := make([]int, target+1)
	for _, x := range stones {
		for a := target; a >= x; a-- {
			dp[a] = maxInt(dp[a], x+dp[a-x])
		}
	}
	return s - 2*dp[target]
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{1, 2, 4}))
	fmt.Printf("Memo: %v\n", solveMemo([]int{1, 2, 4}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{1, 2, 4}))
	fmt.Printf("Optimized: %v\n", solveOptimized([]int{1, 2, 4}))
}
