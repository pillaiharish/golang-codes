package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(n int, cached bool) int {
	base := []int{0, 1, 1}
	var memo map[int]int
	if cached {
		memo = make(map[int]int)
	}
	var visit func(int) int
	visit = func(k int) int {
		if k < len(base) {
			return base[k]
		}
		if v, ok := memo[k]; ok {
			return v
		}
		answer := 0
		for step := 1; step <= 3; step++ {
			answer += visit(k - step)
		}
		if cached {
			memo[k] = answer
		}
		return answer
	}
	return visit(n)
}
func solveRecursive(n int) int { return topDown(n, false) }
func solveMemo(n int) int      { return topDown(n, true) }
func solveTabulated(n int) int {
	base := []int{0, 1, 1}
	dp := make([]int, n+1)
	for i := 0; i <= n; i++ {
		if i < len(base) {
			dp[i] = base[i]
			continue
		}
		for step := 1; step <= 3; step++ {
			dp[i] += dp[i-step]
		}
	}
	return dp[n]
}
func solveOptimized(n int) int {
	history := []int{0, 1, 1}
	if n < len(history) {
		return history[n]
	}
	for i := len(history); i <= n; i++ {
		next := 0
		for _, x := range history {
			next += x
		}
		copy(history, history[1:])
		history[len(history)-1] = next
	}
	return history[len(history)-1]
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
	fmt.Printf("Recursive: %v\n", solveRecursive(0))
	fmt.Printf("Memo: %v\n", solveMemo(0))
	fmt.Printf("Tabulated: %v\n", solveTabulated(0))
	fmt.Printf("Optimized: %v\n", solveOptimized(0))
}
