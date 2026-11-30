package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(m, n int, cached bool) int {
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var visit func(int, int) int
	visit = func(r, c int) int {
		if r >= m || c >= n {
			return 0
		}
		if r == m-1 && c == n-1 {
			return 1
		}
		key := [2]int{r, c}
		if v, ok := memo[key]; ok {
			return v
		}
		v := visit(r+1, c) + visit(r, c+1)
		if cached {
			memo[key] = v
		}
		return v
	}
	return visit(0, 0)
}
func solveRecursive(m, n int) int { return topDown(m, n, false) }
func solveMemo(m, n int) int      { return topDown(m, n, true) }
func solveTabulated(m, n int) int {
	dp := make([][]int, m)
	for r := range dp {
		dp[r] = make([]int, n)
		for c := range dp[r] {
			if r == 0 || c == 0 {
				dp[r][c] = 1
			} else {
				dp[r][c] = dp[r-1][c] + dp[r][c-1]
			}
		}
	}
	return dp[m-1][n-1]
}
func solveOptimized(m, n int) int {
	dp := make([]int, n)
	dp[0] = 1
	for r := 0; r < m; r++ {
		for c := 1; c < n; c++ {
			dp[c] += dp[c-1]
		}
	}
	return dp[n-1]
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
	fmt.Printf("Recursive: %v\n", solveRecursive(2, 4))
	fmt.Printf("Memo: %v\n", solveMemo(2, 4))
	fmt.Printf("Tabulated: %v\n", solveTabulated(2, 4))
	fmt.Printf("Optimized: %v\n", solveOptimized(2, 4))
}
