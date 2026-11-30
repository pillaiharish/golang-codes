package main

func solveTabulated(nums []int) int {
	earnedPoints := points(nums)
	dp := make([]int, len(earnedPoints)+2)
	for value := len(earnedPoints) - 1; value >= 0; value-- {
		dp[value] = maxInt(dp[value+1], earnedPoints[value]+dp[value+2])
	}
	return dp[0]
}
