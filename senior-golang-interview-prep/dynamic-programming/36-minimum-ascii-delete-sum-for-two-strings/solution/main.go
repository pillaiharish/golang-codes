package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func suffixSums(s string) []int {
	out := make([]int, len(s)+1)
	for i := len(s) - 1; i >= 0; i-- {
		out[i] = out[i+1] + int(s[i])
	}
	return out
}
func topDown(a, b string, cached bool) int {
	sa, sb := suffixSums(a), suffixSums(b)
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var visit func(int, int) int
	visit = func(i, j int) int {
		if i == len(a) {
			return sb[j]
		}
		if j == len(b) {
			return sa[i]
		}
		key := [2]int{i, j}
		if v, ok := memo[key]; ok {
			return v
		}
		v := 0
		if a[i] == b[j] {
			v = visit(i+1, j+1)
		} else {
			v = minInt(int(a[i])+visit(i+1, j), int(b[j])+visit(i, j+1))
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
		if i > 0 {
			dp[i][0] = dp[i-1][0] + int(a[i-1])
		}
	}
	for j := 1; j <= len(b); j++ {
		dp[0][j] = dp[0][j-1] + int(b[j-1])
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				dp[i][j] = dp[i-1][j-1]
			} else {
				dp[i][j] = minInt(int(a[i-1])+dp[i-1][j], int(b[j-1])+dp[i][j-1])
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
	for j := 1; j <= len(b); j++ {
		dp[j] = dp[j-1] + int(b[j-1])
	}
	for i := 1; i <= len(a); i++ {
		diagonal := dp[0]
		dp[0] += int(a[i-1])
		for j := 1; j <= len(b); j++ {
			old := dp[j]
			if a[i-1] == b[j-1] {
				dp[j] = diagonal
			} else {
				dp[j] = minInt(int(a[i-1])+dp[j], int(b[j-1])+dp[j-1])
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
	fmt.Printf("Recursive: %v\n", solveRecursive("ab", "b"))
	fmt.Printf("Memo: %v\n", solveMemo("ab", "b"))
	fmt.Printf("Tabulated: %v\n", solveTabulated("ab", "b"))
	fmt.Printf("Optimized: %v\n", solveOptimized("ab", "b"))
}
