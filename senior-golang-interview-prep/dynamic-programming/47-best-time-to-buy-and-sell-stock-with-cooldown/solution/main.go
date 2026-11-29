package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

const negInf = -1 << 30

func topDown(prices []int, cached bool) int {
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var visit func(int, int) int
	visit = func(day, holding int) int {
		if day >= len(prices) {
			if holding == 1 {
				return negInf
			}
			return 0
		}
		key := [2]int{day, holding}
		if v, ok := memo[key]; ok {
			return v
		}
		best := visit(day+1, holding)
		if holding == 1 {
			best = maxInt(best, prices[day]+visit(day+2, 0))
		} else {
			next := visit(day+1, 1)
			if next != negInf {
				best = maxInt(best, -prices[day]+next)
			}
		}
		if cached {
			memo[key] = best
		}
		return best
	}
	return visit(0, 0)
}
func solveRecursive(prices []int) int { return topDown(prices, false) }
func solveMemo(prices []int) int      { return topDown(prices, true) }
func solveTabulated(prices []int) int {
	n := len(prices)
	dp := make([][2]int, n+2)
	dp[n][1], dp[n+1][1] = negInf, negInf
	for day := n - 1; day >= 0; day-- {
		dp[day][0] = dp[day+1][0]
		if dp[day+1][1] != negInf {
			dp[day][0] = maxInt(dp[day][0], -prices[day]+dp[day+1][1])
		}
		dp[day][1] = maxInt(dp[day+1][1], prices[day]+dp[day+2][0])
	}
	return dp[0][0]
}
func solveOptimized(prices []int) int {
	next, next2 := [2]int{0, negInf}, [2]int{0, negInf}
	for day := len(prices) - 1; day >= 0; day-- {
		current := [2]int{next[0], maxInt(next[1], prices[day]+next2[0])}
		if next[1] != negInf {
			current[0] = maxInt(current[0], -prices[day]+next[1])
		}
		next2, next = next, current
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{1, 2, 3, 0, 2}))
	fmt.Printf("Memo: %v\n", solveMemo([]int{1, 2, 3, 0, 2}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{1, 2, 3, 0, 2}))
	fmt.Printf("Optimized: %v\n", solveOptimized([]int{1, 2, 3, 0, 2}))
}
