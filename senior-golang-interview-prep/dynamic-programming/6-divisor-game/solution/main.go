package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(n int, cached bool) bool {
	var memo map[int]bool
	if cached {
		memo = make(map[int]bool)
	}
	var visit func(int) bool
	visit = func(k int) bool {
		if k <= 1 {
			return false
		}
		if v, ok := memo[k]; ok {
			return v
		}
		win := false
		for x := 1; x < k; x++ {
			if k%x == 0 && !visit(k-x) {
				win = true
				break
			}
		}
		if cached {
			memo[k] = win
		}
		return win
	}
	return visit(n)
}
func solveRecursive(n int) bool { return topDown(n, false) }
func solveMemo(n int) bool      { return topDown(n, true) }
func solveTabulated(n int) bool {
	dp := make([]bool, n+1)
	for k := 2; k <= n; k++ {
		for x := 1; x < k; x++ {
			if k%x == 0 && !dp[k-x] {
				dp[k] = true
				break
			}
		}
	}
	return dp[n]
}
func solveOptimized(n int) bool { return n%2 == 0 }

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
	fmt.Printf("Recursive: %v\n", solveRecursive(1))
	fmt.Printf("Memo: %v\n", solveMemo(1))
	fmt.Printf("Tabulated: %v\n", solveTabulated(1))
	fmt.Printf("Optimized: %v\n", solveOptimized(1))
}
