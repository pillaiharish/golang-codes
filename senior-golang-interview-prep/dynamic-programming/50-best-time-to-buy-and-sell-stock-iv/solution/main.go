package main

import (
	"fmt"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

const negInf = -1 << 30

func topDown(prices []int, k int, cached bool) int {
	k = minInt(k, len(prices)/2)
	var memo map[[3]int]int
	if cached {
		memo = make(map[[3]int]int)
	}
	var visit func(int, int, int) int
	visit = func(day, left, holding int) int {
		if day == len(prices) || left == 0 {
			if holding == 1 {
				return negInf
			}
			return 0
		}
		key := [3]int{day, left, holding}
		if v, ok := memo[key]; ok {
			return v
		}
		best := visit(day+1, left, holding)
		if holding == 1 {
			best = maxInt(best, prices[day]+visit(day+1, left-1, 0))
		} else {
			afterBuy := visit(day+1, left, 1)
			if afterBuy != negInf {
				best = maxInt(best, -prices[day]+afterBuy)
			}
		}
		if cached {
			memo[key] = best
		}
		return best
	}
	return visit(0, k, 0)
}
func solveRecursive(k int, prices []int) int { return topDown(prices, k, false) }
func solveMemo(k int, prices []int) int      { return topDown(prices, k, true) }
func solveTabulated(k int, prices []int) int {
	limit := minInt(k, len(prices)/2)
	n := len(prices)
	dp := make([][][2]int, n+1)
	for day := range dp {
		dp[day] = make([][2]int, limit+1)
		dp[day][0][1] = negInf
	}
	for r := 0; r <= limit; r++ {
		dp[n][r][1] = negInf
	}
	for day := n - 1; day >= 0; day-- {
		for left := 1; left <= limit; left++ {
			dp[day][left][0] = dp[day+1][left][0]
			if dp[day+1][left][1] != negInf {
				dp[day][left][0] = maxInt(dp[day][left][0], -prices[day]+dp[day+1][left][1])
			}
			dp[day][left][1] = maxInt(dp[day+1][left][1], prices[day]+dp[day+1][left-1][0])
		}
	}
	return dp[0][limit][0]
}
func rolling(prices []int, k int) int {
	k = minInt(k, len(prices)/2)
	next, current := make([][2]int, k+1), make([][2]int, k+1)
	for r := range next {
		next[r][1] = negInf
	}
	for day := len(prices) - 1; day >= 0; day-- {
		current[0] = [2]int{0, negInf}
		for left := 1; left <= k; left++ {
			current[left][0] = next[left][0]
			if next[left][1] != negInf {
				current[left][0] = maxInt(current[left][0], -prices[day]+next[left][1])
			}
			current[left][1] = maxInt(next[left][1], prices[day]+next[left-1][0])
		}
		next, current = current, next
	}
	return next[k][0]
}
func solveOptimized(k int, prices []int) int {
	if k == 0 || len(prices) < 2 {
		return 0
	}
	if k >= len(prices)/2 {
		profit := 0
		for i := 1; i < len(prices); i++ {
			profit += maxInt(0, prices[i]-prices[i-1])
		}
		return profit
	}
	return rolling(prices, k)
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
	fmt.Printf("Recursive: %v\n", solveRecursive(1, []int{1, 4, 2, 7}))
	fmt.Printf("Memo: %v\n", solveMemo(1, []int{1, 4, 2, 7}))
	fmt.Printf("Tabulated: %v\n", solveTabulated(1, []int{1, 4, 2, 7}))
	fmt.Printf("Optimized: %v\n", solveOptimized(1, []int{1, 4, 2, 7}))
}
