package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(s, p string, cached bool) bool {
	var memo map[[2]int]bool
	if cached {
		memo = make(map[[2]int]bool)
	}
	var visit func(int, int) bool
	visit = func(i, j int) bool {
		if j == len(p) {
			return i == len(s)
		}
		key := [2]int{i, j}
		if v, ok := memo[key]; ok {
			return v
		}
		matched := i < len(s) && (p[j] == '.' || p[j] == s[i])
		v := false
		if j+1 < len(p) && p[j+1] == '*' {
			v = visit(i, j+2) || (matched && visit(i+1, j))
		} else {
			v = matched && visit(i+1, j+1)
		}
		if cached {
			memo[key] = v
		}
		return v
	}
	return visit(0, 0)
}
func solveRecursive(s, p string) bool { return topDown(s, p, false) }
func solveMemo(s, p string) bool      { return topDown(s, p, true) }
func solveTabulated(s, p string) bool {
	m, n := len(s), len(p)
	dp := make([][]bool, m+1)
	for i := range dp {
		dp[i] = make([]bool, n+1)
	}
	dp[m][n] = true
	for i := m; i >= 0; i-- {
		for j := n - 1; j >= 0; j-- {
			matched := i < m && (p[j] == '.' || p[j] == s[i])
			if j+1 < n && p[j+1] == '*' {
				dp[i][j] = dp[i][j+2] || (matched && dp[i+1][j])
			} else {
				dp[i][j] = matched && dp[i+1][j+1]
			}
		}
	}
	return dp[0][0]
}
func solveOptimized(s, p string) bool {
	m, n := len(s), len(p)
	next, current := make([]bool, n+1), make([]bool, n+1)
	for i := m; i >= 0; i-- {
		current[n] = i == m
		for j := n - 1; j >= 0; j-- {
			matched := i < m && (p[j] == '.' || p[j] == s[i])
			if j+1 < n && p[j+1] == '*' {
				current[j] = current[j+2] || (matched && next[j])
			} else {
				current[j] = matched && next[j+1]
			}
		}
		next, current = current, next
	}
	return next[0]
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
	fmt.Printf("Recursive: %v\n", solveRecursive("aaa", "a*"))
	fmt.Printf("Memo: %v\n", solveMemo("aaa", "a*"))
	fmt.Printf("Tabulated: %v\n", solveTabulated("aaa", "a*"))
	fmt.Printf("Optimized: %v\n", solveOptimized("aaa", "a*"))
}
