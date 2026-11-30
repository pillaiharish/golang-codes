package main

import "math/big"

func solveTabulated(nums []int) int {
	dp := make([]state, len(nums))
	for index := range nums {
		dp[index] = state{1, big.NewInt(1)}
		for otherIndex := 0; otherIndex < index; otherIndex++ {
			if nums[otherIndex] < nums[index] {
				candidateLength := dp[otherIndex].length + 1
				if candidateLength > dp[index].length {
					dp[index].length = candidateLength
					dp[index].count.Set(dp[otherIndex].count)
				} else if candidateLength == dp[index].length {
					dp[index].count.Add(dp[index].count, dp[otherIndex].count)
				}
			}
		}
	}
	return totalLongest(dp)
}
