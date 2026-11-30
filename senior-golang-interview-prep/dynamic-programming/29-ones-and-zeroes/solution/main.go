package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

type item struct{ zeros, ones int }

func costs(strs []string) []item {
	out := make([]item, len(strs))
	for i, s := range strs {
		for j := range s {
			if s[j] == '0' {
				out[i].zeros++
			} else {
				out[i].ones++
			}
		}
	}
	return out
}
func topDown(strs []string, m, n int, cached bool) int {
	items := costs(strs)
	var memo map[[3]int]int
	if cached {
		memo = make(map[[3]int]int)
	}
	var visit func(int, int, int) int
	visit = func(i, z, o int) int {
		if i == len(items) {
			return 0
		}
		key := [3]int{i, z, o}
		if v, ok := memo[key]; ok {
			return v
		}
		v := visit(i+1, z, o)
		x := items[i]
		if x.zeros <= z && x.ones <= o {
			v = maxInt(v, 1+visit(i+1, z-x.zeros, o-x.ones))
		}
		if cached {
			memo[key] = v
		}
		return v
	}
	return visit(0, m, n)
}
func solveRecursive(strs []string, m, n int) int { return topDown(strs, m, n, false) }
func solveMemo(strs []string, m, n int) int      { return topDown(strs, m, n, true) }
func solveTabulated(strs []string, m, n int) int {
	items := costs(strs)
	dp := make([][][]int, len(items)+1)
	for i := range dp {
		dp[i] = make([][]int, m+1)
		for z := range dp[i] {
			dp[i][z] = make([]int, n+1)
		}
	}
	for i, x := range items {
		for z := 0; z <= m; z++ {
			for o := 0; o <= n; o++ {
				dp[i+1][z][o] = dp[i][z][o]
				if x.zeros <= z && x.ones <= o {
					dp[i+1][z][o] = maxInt(dp[i+1][z][o], 1+dp[i][z-x.zeros][o-x.ones])
				}
			}
		}
	}
	return dp[len(items)][m][n]
}
func solveOptimized(strs []string, m, n int) int {
	items := costs(strs)
	dp := make([][]int, m+1)
	for z := range dp {
		dp[z] = make([]int, n+1)
	}
	for _, x := range items {
		for z := m; z >= x.zeros; z-- {
			for o := n; o >= x.ones; o-- {
				dp[z][o] = maxInt(dp[z][o], 1+dp[z-x.zeros][o-x.ones])
			}
		}
	}
	return dp[m][n]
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]string{"0", "1", "01"}, 1, 1))
	fmt.Printf("Memo: %v\n", solveMemo([]string{"0", "1", "01"}, 1, 1))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]string{"0", "1", "01"}, 1, 1))
	fmt.Printf("Optimized: %v\n", solveOptimized([]string{"0", "1", "01"}, 1, 1))
}
