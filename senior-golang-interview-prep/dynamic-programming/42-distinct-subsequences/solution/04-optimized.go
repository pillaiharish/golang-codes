package main

import "math/big"

func solveOptimized(s, t string) int {
	dp := make([]big.Int, len(t)+1)
	dp[0].SetInt64(1)
	for firstIndex := 0; firstIndex < len(s); firstIndex++ {
		for secondIndex := len(t); secondIndex >= 1; secondIndex-- {
			if s[firstIndex] == t[secondIndex-1] {
				dp[secondIndex].Add(&dp[secondIndex], &dp[secondIndex-1])
			}
		}
	}
	return int(dp[len(t)].Int64())
}
