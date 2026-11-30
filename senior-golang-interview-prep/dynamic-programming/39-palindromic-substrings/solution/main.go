package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(s string, cached bool) int {
	var memo map[[2]int]bool
	if cached {
		memo = make(map[[2]int]bool)
	}
	var pal func(int, int) bool
	pal = func(l, r int) bool {
		if l >= r {
			return true
		}
		key := [2]int{l, r}
		if v, ok := memo[key]; ok {
			return v
		}
		v := s[l] == s[r] && pal(l+1, r-1)
		if cached {
			memo[key] = v
		}
		return v
	}
	count := 0
	for l := 0; l < len(s); l++ {
		for r := l; r < len(s); r++ {
			if pal(l, r) {
				count++
			}
		}
	}
	return count
}
func solveRecursive(s string) int { return topDown(s, false) }
func solveMemo(s string) int      { return topDown(s, true) }

func solveTabulated(s string) int {
	n := len(s)
	dp := make([][]bool, n)
	for i := range dp {
		dp[i] = make([]bool, n)
	}
	count := 0
	for length := 1; length <= n; length++ {
		for l := 0; l+length <= n; l++ {
			r := l + length - 1
			dp[l][r] = s[l] == s[r] && (length <= 2 || dp[l+1][r-1])
			if dp[l][r] {
				count++
			}
		}
	}
	return count
}
func solveOptimized(s string) int {
	count := 0
	expand := func(l, r int) {
		for l >= 0 && r < len(s) && s[l] == s[r] {
			count++
			l--
			r++
		}
	}
	for c := range s {
		expand(c, c)
		expand(c, c+1)
	}
	return count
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
	fmt.Printf("Recursive: %v\n", solveRecursive("aaa"))
	fmt.Printf("Memo: %v\n", solveMemo("aaa"))
	fmt.Printf("Tabulated: %v\n", solveTabulated("aaa"))
	fmt.Printf("Optimized: %v\n", solveOptimized("aaa"))
}
