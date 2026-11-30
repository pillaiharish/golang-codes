package main

func solveTabulated(nums []int) int {
	dp := make([]int, len(nums))
	best := 0
	for index, value := range nums {
		dp[index] = 1
		for otherIndex := 0; otherIndex < index; otherIndex++ {
			if nums[otherIndex] < value {
				dp[index] = maxInt(dp[index], dp[otherIndex]+1)
			}
		}
		best = maxInt(best, dp[index])
	}
	return best
}
