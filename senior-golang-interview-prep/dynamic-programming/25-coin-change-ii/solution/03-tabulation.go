package main

import "math/big"

func solveTabulated(coins []int, amount int) int {
	k := len(coins)
	dp := make([][]big.Int, k+1)
	for index := range dp {
		dp[index] = make([]big.Int, amount+1)
		dp[index][0].SetInt64(1)
	}
	for index := k - 1; index >= 0; index-- {
		for amountLeft := 1; amountLeft <= amount; amountLeft++ {
			dp[index][amountLeft].Set(&dp[index+1][amountLeft])
			if coins[index] <= amountLeft {
				dp[index][amountLeft].Add(&dp[index][amountLeft], &dp[index][amountLeft-coins[index]])
			}
		}
	}
	return int(dp[0][amount].Int64())
}
