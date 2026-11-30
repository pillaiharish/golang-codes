package main

func solveTabulated(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	dp := make([]int, len(nums)+1)
	dp[0], dp[1] = 0, nums[0]
	for count := 2; count <= len(nums); count++ {
		skip := dp[count-1]
		take := nums[count-1] + dp[count-2]
		dp[count] = maxInt(skip, take)
	}
	return dp[len(nums)]
}
