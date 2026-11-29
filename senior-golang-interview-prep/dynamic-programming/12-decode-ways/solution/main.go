package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func pair(s string, i int) bool { return i+1 < len(s) && (s[i] == '1' || s[i] == '2' && s[i+1] <= '6') }
func topDown(s string, cached bool) int {
	var memo map[int]int
	if cached {
		memo = make(map[int]int)
	}
	var visit func(int) int
	visit = func(i int) int {
		if i == len(s) {
			return 1
		}
		if s[i] == '0' {
			return 0
		}
		if v, ok := memo[i]; ok {
			return v
		}
		v := visit(i + 1)
		if pair(s, i) {
			v += visit(i + 2)
		}
		if cached {
			memo[i] = v
		}
		return v
	}
	return visit(0)
}
func solveRecursive(s string) int { return topDown(s, false) }
func solveMemo(s string) int      { return topDown(s, true) }
func solveTabulated(s string) int {
	n := len(s)
	dp := make([]int, n+2)
	dp[n] = 1
	for i := n - 1; i >= 0; i-- {
		if s[i] != '0' {
			dp[i] = dp[i+1]
			if pair(s, i) {
				dp[i] += dp[i+2]
			}
		}
	}
	return dp[0]
}
func solveOptimized(s string) int {
	next, next2 := 1, 0
	for i := len(s) - 1; i >= 0; i-- {
		cur := 0
		if s[i] != '0' {
			cur = next
			if pair(s, i) {
				cur += next2
			}
		}
		next, next2 = cur, next
	}
	return next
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
	fmt.Printf("Recursive: %v\n", solveRecursive("111"))
	fmt.Printf("Memo: %v\n", solveMemo("111"))
	fmt.Printf("Tabulated: %v\n", solveTabulated("111"))
	fmt.Printf("Optimized: %v\n", solveOptimized("111"))
}
