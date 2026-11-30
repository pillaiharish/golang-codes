package main

func solveTabulated(nums []int) bool {
	target := half(nums)
	if target < 0 {
		return false
	}
	dp := make([][]bool, len(nums)+1)
	for index := range dp {
		dp[index] = make([]bool, target+1)
		dp[index][0] = true
	}
	for index, value := range nums {
		for a := 1; a <= target; a++ {
			dp[index+1][a] = dp[index][a] || (a >= value && dp[index][a-value])
		}
	}
	return dp[len(nums)][target]
}
