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
	var visit func(int, int) int
	visit = func(r, c int) int {
		if r == m-1 && c == n-1 {
			return grid[r][c]
		}
		key := [2]int{r, c}
		if v, ok := memo[key]; ok {
			return v
		}
		best := int(^uint(0) >> 1)
		if r+1 < m {
			best = minInt(best, visit(r+1, c))
		}
		if c+1 < n {
			best = minInt(best, visit(r, c+1))
		}
		v := grid[r][c] + best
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
	dp := make([][]int, m)
	for r := range dp {
		dp[r] = make([]int, n)
		for c := 0; c < n; c++ {
			switch {
			case r == 0 && c == 0:
				dp[r][c] = grid[r][c]
			case r == 0:
				dp[r][c] = dp[r][c-1] + grid[r][c]
			case c == 0:
				dp[r][c] = dp[r-1][c] + grid[r][c]
			default:
				dp[r][c] = minInt(dp[r-1][c], dp[r][c-1]) + grid[r][c]
			}
		}
	}
	return dp[m-1][n-1]
}
func solveOptimized(grid [][]int) int {
	dp := make([]int, len(grid[0]))
	for r, row := range grid {
		for c, x := range row {
			switch {
			case r == 0 && c == 0:
				dp[c] = x
			case r == 0:
				dp[c] = dp[c-1] + x
			case c == 0:
				dp[c] += x
			default:
				dp[c] = minInt(dp[c], dp[c-1]) + x
			}
		}
	}
	return dp[len(dp)-1]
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
	fmt.Printf("Recursive: %v\n", solveRecursive([][]int{{1, 2}, {3, 4}}))
	fmt.Printf("Memo: %v\n", solveMemo([][]int{{1, 2}, {3, 4}}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([][]int{{1, 2}, {3, 4}}))
	fmt.Printf("Optimized: %v\n", solveOptimized([][]int{{1, 2}, {3, 4}}))
}
