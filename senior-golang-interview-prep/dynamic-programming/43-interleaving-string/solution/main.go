package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(a, b, s string, cached bool) bool {
	if len(a)+len(b) != len(s) {
		return false
	}
	var memo map[[2]int]bool
	if cached {
		memo = make(map[[2]int]bool)
	}
	var visit func(int, int) bool
	visit = func(i, j int) bool {
		if i+j == len(s) {
			return true
		}
		key := [2]int{i, j}
		if v, ok := memo[key]; ok {
			return v
		}
		v := (i < len(a) && a[i] == s[i+j] && visit(i+1, j)) || (j < len(b) && b[j] == s[i+j] && visit(i, j+1))
		if cached {
			memo[key] = v
		}
		return v
	}
	return visit(0, 0)
}
func solveRecursive(a, b, s string) bool { return topDown(a, b, s, false) }
func solveMemo(a, b, s string) bool      { return topDown(a, b, s, true) }
func solveTabulated(a, b, s string) bool {
	if len(a)+len(b) != len(s) {
		return false
	}
	dp := make([][]bool, len(a)+1)
	for i := range dp {
		dp[i] = make([]bool, len(b)+1)
	}
	dp[0][0] = true
	for i := 0; i <= len(a); i++ {
		for j := 0; j <= len(b); j++ {
			if i > 0 && a[i-1] == s[i+j-1] {
				dp[i][j] = dp[i][j] || dp[i-1][j]
			}
			if j > 0 && b[j-1] == s[i+j-1] {
				dp[i][j] = dp[i][j] || dp[i][j-1]
			}
		}
	}
	return dp[len(a)][len(b)]
}
func solveOptimized(a, b, s string) bool {
	if len(a)+len(b) != len(s) {
		return false
	}
	if len(a) < len(b) {
		a, b = b, a
	}
	dp := make([]bool, len(b)+1)
	dp[0] = true
	for j := 1; j <= len(b); j++ {
		dp[j] = dp[j-1] && b[j-1] == s[j-1]
	}
	for i := 1; i <= len(a); i++ {
		dp[0] = dp[0] && a[i-1] == s[i-1]
		for j := 1; j <= len(b); j++ {
			dp[j] = (dp[j] && a[i-1] == s[i+j-1]) || (dp[j-1] && b[j-1] == s[i+j-1])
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
	fmt.Printf("Recursive: %v\n", solveRecursive("ab", "cd", "acbd"))
	fmt.Printf("Memo: %v\n", solveMemo("ab", "cd", "acbd"))
	fmt.Printf("Tabulated: %v\n", solveTabulated("ab", "cd", "acbd"))
	fmt.Printf("Optimized: %v\n", solveOptimized("ab", "cd", "acbd"))
}
