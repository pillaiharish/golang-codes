package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(grid [][]int, cached bool) int {
	m, n := len(grid), len(grid[0])
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var need func(int, int) int
	need = func(r, c int) int {
		if r == m-1 && c == n-1 {
			return maxInt(1, 1-grid[r][c])
		}
		key := [2]int{r, c}
		if v, ok := memo[key]; ok {
			return v
		}
		next := int(^uint(0) >> 1)
		if r+1 < m {
			next = minInt(next, need(r+1, c))
		}
		if c+1 < n {
			next = minInt(next, need(r, c+1))
		}
		v := maxInt(1, next-grid[r][c])
		if cached {
			memo[key] = v
		}
		return v
	}
	return need(0, 0)
}
func solveRecursive(grid [][]int) int { return topDown(grid, false) }
func solveMemo(grid [][]int) int      { return topDown(grid, true) }
func solveTabulated(grid [][]int) int {
	m, n := len(grid), len(grid[0])
	inf := int(^uint(0) >> 1)
	dp := make([][]int, m+1)
	for r := range dp {
		dp[r] = make([]int, n+1)
		for c := range dp[r] {
			dp[r][c] = inf
		}
	}
	dp[m][n-1], dp[m-1][n] = 1, 1
	for r := m - 1; r >= 0; r-- {
		for c := n - 1; c >= 0; c-- {
			dp[r][c] = maxInt(1, minInt(dp[r+1][c], dp[r][c+1])-grid[r][c])
		}
	}
	return dp[0][0]
}
func solveOptimized(grid [][]int) int {
	n := len(grid[0])
	dp := make([]int, n+1)
	for c := range dp {
		dp[c] = int(^uint(0) >> 1)
	}
	dp[n-1] = 1
	for r := len(grid) - 1; r >= 0; r-- {
		for c := n - 1; c >= 0; c-- {
			dp[c] = maxInt(1, minInt(dp[c], dp[c+1])-grid[r][c])
		}
	}
	return dp[0]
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
	fmt.Printf("Recursive: %v\n", solveRecursive([][]int{{-3, 5}, {-1, -2}}))
	fmt.Printf("Memo: %v\n", solveMemo([][]int{{-3, 5}, {-1, -2}}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([][]int{{-3, 5}, {-1, -2}}))
	fmt.Printf("Optimized: %v\n", solveOptimized([][]int{{-3, 5}, {-1, -2}}))
}
