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
func solveRecursive(prices []int) int { return topDown(prices, 1, false) }
func solveMemo(prices []int) int      { return topDown(prices, 1, true) }
func solveTabulated(prices []int) int {
	limit := minInt(1, len(prices)/2)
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
func solveOptimized(prices []int) int {
	if len(prices) == 0 {
		return 0
	}
	lowest, best := prices[0], 0
	for _, price := range prices[1:] {
		best = maxInt(best, price-lowest)
		lowest = minInt(lowest, price)
	}
	return best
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{5, 2, 6, 1, 4}))
	fmt.Printf("Memo: %v\n", solveMemo([]int{5, 2, 6, 1, 4}))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{5, 2, 6, 1, 4}))
	fmt.Printf("Optimized: %v\n", solveOptimized([]int{5, 2, 6, 1, 4}))
}
