package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(cost []int, cached bool) int {
	var memo map[int]int
	if cached {
		memo = make(map[int]int)
	}
	var visit func(int) int
	visit = func(i int) int {
		if i < 2 {
			return 0
		}
		if v, ok := memo[i]; ok {
			return v
		}
		v := minInt(visit(i-1)+cost[i-1], visit(i-2)+cost[i-2])
		if cached {
			memo[i] = v
		}
		return v
	}
	return visit(len(cost))
}
func solveRecursive(cost []int) int { return topDown(cost, false) }
func solveMemo(cost []int) int      { return topDown(cost, true) }
func solveTabulated(cost []int) int {
	dp := make([]int, len(cost)+1)
	for i := 2; i <= len(cost); i++ {
		dp[i] = minInt(dp[i-1]+cost[i-1], dp[i-2]+cost[i-2])
	}
	return dp[len(cost)]
}
func solveOptimized(cost []int) int {
	a, b := 0, 0
	for i := 2; i <= len(cost); i++ {
		a, b = b, minInt(b+cost[i-1], a+cost[i-2])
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{4, 7, 2}))
	fmt.Printf("Memo: %v\n", solveMemo([]int{4, 7, 2}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{4, 7, 2}))
	fmt.Printf("Optimized: %v\n", solveOptimized([]int{4, 7, 2}))
}
