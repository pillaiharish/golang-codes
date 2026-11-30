package main

func solveOptimized(nums []int) bool {
	target := half(nums)
	if target < 0 {
		return false
	}
	dp := make([]bool, target+1)
	dp[0] = true
	for _, value := range nums {
		for a := target; a >= value; a-- {
			dp[a] = dp[a] || dp[a-value]
		}
	}
	return dp[target]
}
