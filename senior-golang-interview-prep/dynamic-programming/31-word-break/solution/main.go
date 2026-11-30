package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func dictionary(words []string) map[string]bool {
	d := make(map[string]bool)
	for _, w := range words {
		d[w] = true
	}
	return d
}
func topDown(s string, words []string, cached bool) bool {
	dict := dictionary(words)
	var memo map[int]bool
	if cached {
		memo = make(map[int]bool)
	}
	var visit func(int) bool
	visit = func(i int) bool {
		if i == len(s) {
			return true
		}
		if v, ok := memo[i]; ok {
			return v
		}
		v := false
		for j := i + 1; j <= len(s); j++ {
			if dict[s[i:j]] && visit(j) {
				v = true
				break
			}
		}
		if cached {
			memo[i] = v
		}
		return v
	}
	return visit(0)
}
func solveRecursive(s string, words []string) bool { return topDown(s, words, false) }
func solveMemo(s string, words []string) bool      { return topDown(s, words, true) }
func solveTabulated(s string, words []string) bool {
	dict := dictionary(words)
	dp := make([]bool, len(s)+1)
	dp[0] = true
	for end := 1; end <= len(s); end++ {
		for start := 0; start < end; start++ {
			if dp[start] && dict[s[start:end]] {
				dp[end] = true
				break
			}
		}
	}
	return dp[len(s)]
}
func solveOptimized(s string, words []string) bool {
	dict := dictionary(words)
	limit := 0
	for _, w := range words {
		limit = maxInt(limit, len(w))
	}
	dp := make([]bool, len(s)+1)
	dp[0] = true
	for end := 1; end <= len(s); end++ {
		for size := 1; size <= limit && size <= end; size++ {
			if dp[end-size] && dict[s[end-size:end]] {
				dp[end] = true
				break
			}
		}
	}
	return dp[len(s)]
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
	fmt.Printf("Recursive: %v\n", solveRecursive("gogo", []string{"go"}))
	fmt.Printf("Memo: %v\n", solveMemo("gogo", []string{"go"}))
	fmt.Printf("Tabulated: %v\n", solveTabulated("gogo", []string{"go"}))
	fmt.Printf("Optimized: %v\n", solveOptimized("gogo", []string{"go"}))
}
