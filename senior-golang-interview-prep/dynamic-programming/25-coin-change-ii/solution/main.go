package main

import (
	"fmt"
	"math/big"
)

// Each module is independent. Run go run . or go test ./... here.
// The uncached recursive baseline is intentionally limited to small examples.

func topDown(coins []int, amount int, cached bool) int {
	var memo map[[2]int]int
	if cached {
		memo = make(map[[2]int]int)
	}
	var visit func(int, int) int
	visit = func(i, a int) int {
		if a == 0 {
			return 1
		}
		if i == len(coins) {
			return 0
		}
		key := [2]int{i, a}
		if v, ok := memo[key]; ok {
			return v
		}
		v := visit(i+1, a)
		if coins[i] <= a {
			v += visit(i, a-coins[i])
		}
		if cached {
			memo[key] = v
		}
		return v
	}
	return visit(0, amount)
}
func solveRecursive(coins []int, amount int) int { return topDown(coins, amount, false) }
func solveMemo(coins []int, amount int) int      { return topDown(coins, amount, true) }
func solveTabulated(coins []int, amount int) int {
	k := len(coins)
	dp := make([][]big.Int, k+1)
	for i := range dp {
		dp[i] = make([]big.Int, amount+1)
		dp[i][0].SetInt64(1)
	}
	for i := k - 1; i >= 0; i-- {
		for a := 1; a <= amount; a++ {
			dp[i][a].Set(&dp[i+1][a])
			if coins[i] <= a {
				dp[i][a].Add(&dp[i][a], &dp[i][a-coins[i]])
			}
		}
	}
	return int(dp[0][amount].Int64())
}
func solveOptimized(coins []int, amount int) int {
	dp := make([]big.Int, amount+1)
	dp[0].SetInt64(1)
	for _, coin := range coins {
		for a := coin; a <= amount; a++ {
			dp[a].Add(&dp[a], &dp[a-coin])
		}
	}
	return int(dp[amount].Int64())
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
	fmt.Printf("Recursive: %v\n", solveRecursive([]int{1, 2}, 3))
	fmt.Printf("Memo: %v\n", solveMemo([]int{1, 2}, 3))
	fmt.Printf("Tabulated: %v\n", solveTabulated([]int{1, 2}, 3))
	fmt.Printf("Optimized: %v\n", solveOptimized([]int{1, 2}, 3))
}
