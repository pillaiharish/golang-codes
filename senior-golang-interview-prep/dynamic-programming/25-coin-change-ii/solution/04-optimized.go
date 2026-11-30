package main

import "math/big"

func solveOptimized(coins []int, amount int) int {
	dp := make([]big.Int, amount+1)
	dp[0].SetInt64(1)
	for _, coin := range coins {
		for amountLeft := coin; amountLeft <= amount; amountLeft++ {
			dp[amountLeft].Add(&dp[amountLeft], &dp[amountLeft-coin])
		}
	}
	return int(dp[amount].Int64())
}
