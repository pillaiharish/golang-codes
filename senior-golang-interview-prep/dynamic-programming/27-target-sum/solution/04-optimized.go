package main

func solveOptimized(nums []int, target int) int {
	goal := subsetTarget(nums, target)
	if goal < 0 {
		return 0
	}
	dp := make([]int, goal+1)
	dp[0] = 1
	for _, value := range nums {
		for a := goal; a >= value; a-- {
			dp[a] += dp[a-value]
		}
	}
	return dp[goal]
}
