package main

func solveTabulated(nums []int) int {
	dp := make([]int, len(nums))
	dp[0] = nums[0]
	best := dp[0]
	for index := 1; index < len(nums); index++ {
		dp[index] = maxInt(nums[index], dp[index-1]+nums[index])
		best = maxInt(best, dp[index])
	}
	return best
}
