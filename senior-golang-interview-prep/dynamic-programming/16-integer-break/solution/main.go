package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(n int, cached bool) int {
	var memo map[int]int
	if cached {
		memo = make(map[int]int)
	}
	var visit func(int) int
	visit = func(k int) int {
		if k < 2 {
			return 0
		}
		if v, ok := memo[k]; ok {
			return v
		}
		best := 0
		for j := 1; j < k; j++ {
			best = maxInt(best, j*maxInt(k-j, visit(k-j)))
		}
		if cached {
			memo[k] = best
		}
		return best
	}
	return visit(n)
}
func solveRecursive(n int) int { return topDown(n, false) }
func solveMemo(n int) int      { return topDown(n, true) }
func solveTabulated(n int) int {
	dp := make([]int, n+1)
	for k := 2; k <= n; k++ {
		for j := 1; j < k; j++ {
			dp[k] = maxInt(dp[k], j*maxInt(k-j, dp[k-j]))
		}
	}
	return dp[n]
}
func solveOptimized(n int) int {
	if n <= 3 {
		return n - 1
	}
	product := 1
	for n > 4 {
		product *= 3
		n -= 3
	}
	return product * n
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
	fmt.Printf("Recursive: %v\n", solveRecursive(2))
	fmt.Printf("Memo: %v\n", solveMemo(2))
	fmt.Printf("Tabulated: %v\n", solveTabulated(2))
	fmt.Printf("Optimized: %v\n", solveOptimized(2))
}
