package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(matrix []string, cached bool) int {
	m, n := len(matrix), len(matrix[0])
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var side func(int, int) int
	side = func(r, c int) int {
		if r >= m || c >= n || matrix[r][c] == '0' {
			return 0
		}
		key := [2]int{r, c}
		if v, ok := memo[key]; ok {
			return v
		}
		v := 1 + minInt(side(r+1, c), minInt(side(r, c+1), side(r+1, c+1)))
		if cached {
			memo[key] = v
		}
		return v
	}
	best := 0
	for r := 0; r < m; r++ {
		for c := 0; c < n; c++ {
			best = maxInt(best, side(r, c))
		}
	}
	return best * best
}
func solveRecursive(matrix []string) int { return topDown(matrix, false) }
func solveMemo(matrix []string) int      { return topDown(matrix, true) }
func solveTabulated(matrix []string) int {
	m, n := len(matrix), len(matrix[0])
	dp := make([][]int, m+1)
	for r := range dp {
		dp[r] = make([]int, n+1)
	}
	best := 0
	for r := m - 1; r >= 0; r-- {
		for c := n - 1; c >= 0; c-- {
			if matrix[r][c] == '1' {
				dp[r][c] = 1 + minInt(dp[r+1][c], minInt(dp[r][c+1], dp[r+1][c+1]))
				best = maxInt(best, dp[r][c])
			}
		}
	}
	return best * best
}
func solveOptimized(matrix []string) int {
	n := len(matrix[0])
	dp := make([]int, n+1)
	best := 0
	for r := len(matrix) - 1; r >= 0; r-- {
		diagonal := 0
		for c := n - 1; c >= 0; c-- {
			below := dp[c]
			if matrix[r][c] == '1' {
				dp[c] = 1 + minInt(dp[c], minInt(dp[c+1], diagonal))
				best = maxInt(best, dp[c])
			} else {
				dp[c] = 0
			}
			diagonal = below
		}
	}
	return best * best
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]string{"11", "11"}))
	fmt.Printf("Memo: %v\n", solveMemo([]string{"11", "11"}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]string{"11", "11"}))
	fmt.Printf("Optimized: %v\n", solveOptimized([]string{"11", "11"}))
}
