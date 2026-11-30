package main

import "math/big"

func solveTabulated(s, t string) int {
	dp := make([][]big.Int, len(s)+1)
	for firstIndex := range dp {
		dp[firstIndex] = make([]big.Int, len(t)+1)
		dp[firstIndex][0].SetInt64(1)
	}
	for firstIndex := 1; firstIndex <= len(s); firstIndex++ {
		for secondIndex := 1; secondIndex <= len(t); secondIndex++ {
			dp[firstIndex][secondIndex].Set(&dp[firstIndex-1][secondIndex])
			if s[firstIndex-1] == t[secondIndex-1] {
				dp[firstIndex][secondIndex].Add(&dp[firstIndex][secondIndex], &dp[firstIndex-1][secondIndex-1])
			}
		}
	}
	return int(dp[len(s)][len(t)].Int64())
}
