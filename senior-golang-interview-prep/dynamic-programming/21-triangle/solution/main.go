package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(triangle [][]int, cached bool) int {
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var visit func(int, int) int
	visit = func(r, c int) int {
		if r == len(triangle)-1 {
			return triangle[r][c]
		}
		key := [2]int{r, c}
		if v, ok := memo[key]; ok {
			return v
		}
		v := triangle[r][c] + minInt(visit(r+1, c), visit(r+1, c+1))
		if cached {
			memo[key] = v
		}
		return v
	}
	return visit(0, 0)
}
func solveRecursive(triangle [][]int) int { return topDown(triangle, false) }
func solveMemo(triangle [][]int) int      { return topDown(triangle, true) }
func solveTabulated(triangle [][]int) int {
	n := len(triangle)
	dp := make([][]int, n)
	for r := n - 1; r >= 0; r-- {
		dp[r] = append([]int(nil), triangle[r]...)
		if r+1 < n {
			for c := range dp[r] {
				dp[r][c] += minInt(dp[r+1][c], dp[r+1][c+1])
			}
		}
	}
	return dp[0][0]
}
func solveOptimized(triangle [][]int) int {
	dp := append([]int(nil), triangle[len(triangle)-1]...)
	for r := len(triangle) - 2; r >= 0; r-- {
		for c := 0; c <= r; c++ {
			dp[c] = triangle[r][c] + minInt(dp[c], dp[c+1])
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
	fmt.Printf("Recursive: %v\n", solveRecursive([][]int{{1}, {2, 3}, {4, 5, 6}}))
	fmt.Printf("Memo: %v\n", solveMemo([][]int{{1}, {2, 3}, {4, 5, 6}}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([][]int{{1}, {2, 3}, {4, 5, 6}}))
	fmt.Printf("Optimized: %v\n", solveOptimized([][]int{{1}, {2, 3}, {4, 5, 6}}))
}
