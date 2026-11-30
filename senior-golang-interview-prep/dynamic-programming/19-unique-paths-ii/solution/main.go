package main

import (
	"fmt"
	"math/big"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(grid [][]int, cached bool) int {
	m, n := len(grid), len(grid[0])
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var visit func(int, int) int
	visit = func(r, c int) int {
		if r >= m || c >= n || grid[r][c] == 1 {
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
func solveRecursive(grid [][]int) int { return topDown(grid, false) }
func solveMemo(grid [][]int) int      { return topDown(grid, true) }
func solveTabulated(grid [][]int) int {
	m, n := len(grid), len(grid[0])
	dp := make([][]big.Int, m)
	for r := range dp {
		dp[r] = make([]big.Int, n)
		for c := 0; c < n; c++ {
			if grid[r][c] == 1 {
				continue
			}
			if r == 0 && c == 0 {
				dp[r][c].SetInt64(1)
				continue
			}
			if r > 0 {
				dp[r][c].Add(&dp[r][c], &dp[r-1][c])
			}
			if c > 0 {
				dp[r][c].Add(&dp[r][c], &dp[r][c-1])
			}
		}
	}
	return int(dp[m-1][n-1].Int64())
}
func solveOptimized(grid [][]int) int {
	n := len(grid[0])
	dp := make([]big.Int, n)
	dp[0].SetInt64(1)
	for _, row := range grid {
		for c, x := range row {
			if x == 1 {
				dp[c].SetInt64(0)
			} else if c > 0 {
				dp[c].Add(&dp[c], &dp[c-1])
			}
		}
	}
	return int(dp[n-1].Int64())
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
	fmt.Printf("Recursive: %v\n", solveRecursive([][]int{{0, 1}, {0, 0}}))
	fmt.Printf("Memo: %v\n", solveMemo([][]int{{0, 1}, {0, 0}}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([][]int{{0, 1}, {0, 0}}))
	fmt.Printf("Optimized: %v\n", solveOptimized([][]int{{0, 1}, {0, 0}}))
}
