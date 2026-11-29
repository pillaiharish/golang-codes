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
	visit = func(a int) int {
		if a == 0 {
			return 0
		}
		if v, ok := memo[a]; ok {
			return v
		}
		best := a
		for q := 1; q*q <= a; q++ {
			best = minInt(best, 1+visit(a-q*q))
		}
		if cached {
			memo[a] = best
		}
		return best
	}
	return visit(n)
}
func solveRecursive(n int) int { return topDown(n, false) }
func solveMemo(n int) int      { return topDown(n, true) }
func solveTabulated(n int) int {
	dp := make([]int, n+1)
	for a := 1; a <= n; a++ {
		dp[a] = a
		for q := 1; q*q <= a; q++ {
			dp[a] = minInt(dp[a], 1+dp[a-q*q])
		}
	}
	return dp[n]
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
	fmt.Printf("Recursive: %v\n", solveRecursive(0))
	fmt.Printf("Memo: %v\n", solveMemo(0))
	fmt.Printf("Tabulated: %v\n", solveTabulated(0))
}
