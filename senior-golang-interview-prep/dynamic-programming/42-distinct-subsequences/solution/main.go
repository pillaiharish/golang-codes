package main

import (
	"fmt"
	"math/big"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(s, t string, cached bool) int {
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var visit func(int, int) int
	visit = func(i, j int) int {
		if j == len(t) {
			return 1
		}
		if len(s)-i < len(t)-j {
			return 0
		}
		key := [2]int{i, j}
		if v, ok := memo[key]; ok {
			return v
		}
		v := visit(i+1, j)
		if s[i] == t[j] {
			v += visit(i+1, j+1)
		}
		if cached {
			memo[key] = v
		}
		return v
	}
	return visit(0, 0)
}
func solveRecursive(s, t string) int { return topDown(s, t, false) }
func solveMemo(s, t string) int      { return topDown(s, t, true) }
func solveTabulated(s, t string) int {
	dp := make([][]big.Int, len(s)+1)
	for i := range dp {
		dp[i] = make([]big.Int, len(t)+1)
		dp[i][0].SetInt64(1)
	}
	for i := 1; i <= len(s); i++ {
		for j := 1; j <= len(t); j++ {
			dp[i][j].Set(&dp[i-1][j])
			if s[i-1] == t[j-1] {
				dp[i][j].Add(&dp[i][j], &dp[i-1][j-1])
			}
		}
	}
	return int(dp[len(s)][len(t)].Int64())
}
func solveOptimized(s, t string) int {
	dp := make([]big.Int, len(t)+1)
	dp[0].SetInt64(1)
	for i := 0; i < len(s); i++ {
		for j := len(t); j >= 1; j-- {
			if s[i] == t[j-1] {
				dp[j].Add(&dp[j], &dp[j-1])
			}
		}
	}
	return int(dp[len(t)].Int64())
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
	fmt.Printf("Recursive: %v\n", solveRecursive("aaaa", "aa"))
	fmt.Printf("Memo: %v\n", solveMemo("aaaa", "aa"))
	fmt.Printf("Tabulated: %v\n", solveTabulated("aaaa", "aa"))
	fmt.Printf("Optimized: %v\n", solveOptimized("aaaa", "aa"))
}
