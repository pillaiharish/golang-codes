package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(s, t string, cached bool) bool {
	var memo map[[2]int]bool
	if cached {
		memo = make(map[[2]int]bool)
	}
	var visit func(int, int) bool
	visit = func(i, j int) bool {
		if i == len(s) {
			return true
		}
		if j == len(t) {
			return false
		}
		key := [2]int{i, j}
		if v, ok := memo[key]; ok {
			return v
		}
		answer := visit(i, j+1) || (s[i] == t[j] && visit(i+1, j+1))
		if cached {
			memo[key] = answer
		}
		return answer
	}
	return visit(0, 0)
}
func solveRecursive(s, t string) bool { return topDown(s, t, false) }
func solveMemo(s, t string) bool      { return topDown(s, t, true) }
func solveTabulated(s, t string) bool {
	dp := make([][]bool, len(s)+1)
	for i := range dp {
		dp[i] = make([]bool, len(t)+1)
	}
	for j := 0; j <= len(t); j++ {
		dp[0][j] = true
	}
	for i := 1; i <= len(s); i++ {
		for j := 1; j <= len(t); j++ {
			dp[i][j] = dp[i][j-1] || (s[i-1] == t[j-1] && dp[i-1][j-1])
		}
	}
	return dp[len(s)][len(t)]
}
func solveOptimized(s, t string) bool {
	i := 0
	for j := 0; j < len(t) && i < len(s); j++ {
		if s[i] == t[j] {
			i++
		}
	}
	return i == len(s)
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
	fmt.Printf("Recursive: %v\n", solveRecursive("ace", "abcde"))
	fmt.Printf("Memo: %v\n", solveMemo("ace", "abcde"))
	fmt.Printf("Tabulated: %v\n", solveTabulated("ace", "abcde"))
	fmt.Printf("Optimized: %v\n", solveOptimized("ace", "abcde"))
}
