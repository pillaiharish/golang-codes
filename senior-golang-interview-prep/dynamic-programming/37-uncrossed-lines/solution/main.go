package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(a, b []int, cached bool) int {
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var visit func(int, int) int
	visit = func(i, j int) int {
		if i == len(a) || j == len(b) {
			return 0
		}
		key := [2]int{i, j}
		if v, ok := memo[key]; ok {
			return v
		}
		v := 0
		if a[i] == b[j] {
			v = 1 + visit(i+1, j+1)
		} else {
			v = maxInt(visit(i+1, j), visit(i, j+1))
		}
		if cached {
			memo[key] = v
		}
		return v
	}
	return visit(0, 0)
}
func solveRecursive(a, b []int) int { return topDown(a, b, false) }
func solveMemo(a, b []int) int      { return topDown(a, b, true) }
func solveTabulated(a, b []int) int {
	dp := make([][]int, len(a)+1)
	for i := range dp {
		dp[i] = make([]int, len(b)+1)
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				dp[i][j] = 1 + dp[i-1][j-1]
			} else {
				dp[i][j] = maxInt(dp[i-1][j], dp[i][j-1])
			}
		}
	}
	return dp[len(a)][len(b)]
}
func solveOptimized(a, b []int) int {
	if len(a) < len(b) {
		a, b = b, a
	}
	dp := make([]int, len(b)+1)
	for i := 1; i <= len(a); i++ {
		diagonal := 0
		for j := 1; j <= len(b); j++ {
			old := dp[j]
			if a[i-1] == b[j-1] {
				dp[j] = diagonal + 1
			} else {
				dp[j] = maxInt(dp[j], dp[j-1])
			}
			diagonal = old
		}
	}
	return dp[len(b)]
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{1, 3, 2}, []int{1, 2, 3}))
	fmt.Printf("Memo: %v\n", solveMemo([]int{1, 3, 2}, []int{1, 2, 3}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{1, 3, 2}, []int{1, 2, 3}))
	fmt.Printf("Optimized: %v\n", solveOptimized([]int{1, 3, 2}, []int{1, 2, 3}))
}
