package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func palindromes(s string) [][]bool {
	n := len(s)
	pal := make([][]bool, n)
	for i := range pal {
		pal[i] = make([]bool, n)
	}
	for l := n - 1; l >= 0; l-- {
		for r := l; r < n; r++ {
			pal[l][r] = s[l] == s[r] && (r-l < 2 || pal[l+1][r-1])
		}
	}
	return pal
}
func topDown(s string, cached bool) int {
	if len(s) == 0 {
		return 0
	}
	pal := palindromes(s)
	var memo map[int]int
	if cached {
		memo = make(map[int]int)
	}
	var pieces func(int) int
	pieces = func(i int) int {
		if i == len(s) {
			return 0
		}
		if v, ok := memo[i]; ok {
			return v
		}
		best := len(s) - i
		for end := i; end < len(s); end++ {
			if pal[i][end] {
				best = minInt(best, 1+pieces(end+1))
			}
		}
		if cached {
			memo[i] = best
		}
		return best
	}
	return pieces(0) - 1
}
func solveRecursive(s string) int { return topDown(s, false) }
func solveMemo(s string) int      { return topDown(s, true) }
func solveTabulated(s string) int {
	if len(s) == 0 {
		return 0
	}
	pal := palindromes(s)
	dp := make([]int, len(s)+1)
	for end := 1; end <= len(s); end++ {
		dp[end] = end
		for start := 0; start < end; start++ {
			if pal[start][end-1] {
				dp[end] = minInt(dp[end], dp[start]+1)
			}
		}
	}
	return dp[len(s)] - 1
}
func solveOptimized(s string) int {
	if len(s) == 0 {
		return 0
	}
	cuts := make([]int, len(s)+1)
	for i := range cuts {
		cuts[i] = i - 1
	}
	expand := func(l, r int) {
		for l >= 0 && r < len(s) && s[l] == s[r] {
			cuts[r+1] = minInt(cuts[r+1], cuts[l]+1)
			l--
			r++
		}
	}
	for center := range s {
		expand(center, center)
		expand(center, center+1)
	}
	return cuts[len(s)]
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
	fmt.Printf("Recursive: %v\n", solveRecursive("aab"))
	fmt.Printf("Memo: %v\n", solveMemo("aab"))
	fmt.Printf("Tabulated: %v\n", solveTabulated("aab"))
	fmt.Printf("Optimized: %v\n", solveOptimized("aab"))
}
