package main

import "math/big"

func solveTabulated(nums []int, target int) int {
	dp := make([]big.Int, target+1)
	dp[0].SetInt64(1)
	for a := 1; a <= target; a++ {
		for _, value := range nums {
			if value <= a {
				dp[a].Add(&dp[a], &dp[a-value])
			}
		}
	}
	return int(dp[target].Int64())
}
