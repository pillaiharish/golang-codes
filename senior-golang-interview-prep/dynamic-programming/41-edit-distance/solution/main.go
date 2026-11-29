package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(a, b string, cached bool) int {
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var visit func(int, int) int
	visit = func(i, j int) int {
		if i == len(a) {
			return len(b) - j
		}
		if j == len(b) {
			return len(a) - i
		}
		key := [2]int{i, j}
		if v, ok := memo[key]; ok {
			return v
		}
		v := 0
		if a[i] == b[j] {
			v = visit(i+1, j+1)
		} else {
			v = 1 + minInt(visit(i+1, j), minInt(visit(i, j+1), visit(i+1, j+1)))
		}
		if cached {
			memo[key] = v
		}
		return v
	}
	return visit(0, 0)
}
func solveRecursive(a, b string) int { return topDown(a, b, false) }
func solveMemo(a, b string) int      { return topDown(a, b, true) }
func solveTabulated(a, b string) int {
	dp := make([][]int, len(a)+1)
	for i := range dp {
		dp[i] = make([]int, len(b)+1)
		dp[i][0] = i
	}
	for j := 0; j <= len(b); j++ {
		dp[0][j] = j
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				dp[i][j] = dp[i-1][j-1]
			} else {
				dp[i][j] = 1 + minInt(dp[i-1][j], minInt(dp[i][j-1], dp[i-1][j-1]))
			}
		}
	}
	return dp[len(a)][len(b)]
}
func solveOptimized(a, b string) int {
	if len(a) < len(b) {
		a, b = b, a
	}
	dp := make([]int, len(b)+1)
	for j := range dp {
		dp[j] = j
	}
	for i := 1; i <= len(a); i++ {
		diagonal := dp[0]
		dp[0] = i
		for j := 1; j <= len(b); j++ {
			old := dp[j]
			if a[i-1] == b[j-1] {
				dp[j] = diagonal
			} else {
				dp[j] = 1 + minInt(dp[j], minInt(dp[j-1], diagonal))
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
	fmt.Printf("Recursive: %v\n", solveRecursive("cat", "cut"))
	fmt.Printf("Memo: %v\n", solveMemo("cat", "cut"))
	fmt.Printf("Tabulated: %v\n", solveTabulated("cat", "cut"))
	fmt.Printf("Optimized: %v\n", solveOptimized("cat", "cut"))
}
