package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(s string, cached bool) string {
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
	bestStart, bestLen := 0, 0
	for l := 0; l < len(s); l++ {
		for r := l; r < len(s); r++ {
			if r-l+1 > bestLen && pal(l, r) {
				bestStart, bestLen = l, r-l+1
			}
		}
	}
	return s[bestStart : bestStart+bestLen]
}
func solveRecursive(s string) string { return topDown(s, false) }
func solveMemo(s string) string      { return topDown(s, true) }

func solveTabulated(s string) string {
	n := len(s)
	dp := make([][]bool, n)
	for i := range dp {
		dp[i] = make([]bool, n)
	}
	start, size := 0, 0
	for length := 1; length <= n; length++ {
		for l := 0; l+length <= n; l++ {
			r := l + length - 1
			dp[l][r] = s[l] == s[r] && (length <= 2 || dp[l+1][r-1])
			if dp[l][r] && length > size {
				start, size = l, length
			}
		}
	}
	return s[start : start+size]
}
func solveOptimized(s string) string {
	start, size := 0, 0
	expand := func(l, r int) {
		for l >= 0 && r < len(s) && s[l] == s[r] {
			if r-l+1 > size {
				start, size = l, r-l+1
			}
			l--
			r++
		}
	}
	for c := range s {
		expand(c, c)
		expand(c, c+1)
	}
	return s[start : start+size]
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
	fmt.Printf("Recursive: %v\n", solveRecursive("cbbd"))
	fmt.Printf("Memo: %v\n", solveMemo("cbbd"))
	fmt.Printf("Tabulated: %v\n", solveTabulated("cbbd"))
	fmt.Printf("Optimized: %v\n", solveOptimized("cbbd"))
}
