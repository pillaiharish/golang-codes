package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(s string, cached bool) int {
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var visit func(int, int) int
	visit = func(l, r int) int {
		if l > r {
			return 0
		}
		if l == r {
			return 1
		}
		key := [2]int{l, r}
		if v, ok := memo[key]; ok {
			return v
		}
		v := 0
		if s[l] == s[r] {
			v = 2 + visit(l+1, r-1)
		} else {
			v = maxInt(visit(l+1, r), visit(l, r-1))
		}
		if cached {
			memo[key] = v
		}
		return v
	}
	return visit(0, len(s)-1)
}
func solveRecursive(s string) int { return topDown(s, false) }
func solveMemo(s string) int      { return topDown(s, true) }
func solveTabulated(s string) int {
	n := len(s)
	if n == 0 {
		return 0
	}
	dp := make([][]int, n)
	for i := range dp {
		dp[i] = make([]int, n)
	}
	for l := n - 1; l >= 0; l-- {
		dp[l][l] = 1
		for r := l + 1; r < n; r++ {
			if s[l] == s[r] {
				dp[l][r] = 2
				if l+1 < r {
					dp[l][r] += dp[l+1][r-1]
				}
			} else {
				dp[l][r] = maxInt(dp[l+1][r], dp[l][r-1])
			}
		}
	}
	return dp[0][n-1]
}
func solveOptimized(s string) int {
	n := len(s)
	if n == 0 {
		return 0
	}
	dp := make([]int, n)
	for l := n - 1; l >= 0; l-- {
		diagonal := 0
		dp[l] = 1
		for r := l + 1; r < n; r++ {
			below := dp[r]
			if s[l] == s[r] {
				dp[r] = 2 + diagonal
			} else {
				dp[r] = maxInt(dp[r], dp[r-1])
			}
			diagonal = below
		}
	}
	return dp[n-1]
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
	fmt.Printf("Recursive: %v\n", solveRecursive("bbbab"))
	fmt.Printf("Memo: %v\n", solveMemo("bbbab"))
	fmt.Printf("Tabulated: %v\n", solveTabulated("bbbab"))
	fmt.Printf("Optimized: %v\n", solveOptimized("bbbab"))
}
