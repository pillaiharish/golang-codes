package main

func solveTabulated(start, end, profit []int) int {
	jobs, next := prepare(start, end, profit)
	dp := make([]int, len(jobs)+1)
	for index := len(jobs) - 1; index >= 0; index-- {
		dp[index] = maxInt(dp[index+1], jobs[index].profit+dp[next[index]])
	}
	return dp[0]
}
