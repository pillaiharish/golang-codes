package main

func solveOptimized(nums []int) bool {
	total := 0
	for _, x := range nums {
		total += x
	}
	if total%2 != 0 {
		return false
	}
	target := total / 2

	dp := make([]bool, target+1)
	dp[0] = true // The empty subset makes sum 0.

	for _, num := range nums {
		for s := target; s >= num; s-- {
			dp[s] = dp[s] || dp[s-num]
		}
	}
	return dp[target]
}
