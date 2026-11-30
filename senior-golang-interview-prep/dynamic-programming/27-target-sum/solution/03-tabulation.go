package main

func solveTabulated(nums []int, target int) int {
	goal := subsetTarget(nums, target)
	if goal < 0 {
		return 0
	}
	dp := make([][]int, len(nums)+1)
	for index := range dp {
		dp[index] = make([]int, goal+1)
	}
	dp[0][0] = 1
	for index, value := range nums {
		for a := 0; a <= goal; a++ {
			dp[index+1][a] = dp[index][a]
			if a >= value {
				dp[index+1][a] += dp[index][a-value]
			}
		}
	}
	return dp[len(nums)][goal]
}
