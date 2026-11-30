package main

func solveTabulated(cost []int) int {
	dp := make([]int, len(cost)+1)
	// Reaching either starting position is free.
	dp[0], dp[1] = 0, 0
	for step := 2; step <= len(cost); step++ {
		fromPrevious := dp[step-1] + cost[step-1]
		fromTwoBack := dp[step-2] + cost[step-2]
		dp[step] = minInt(fromPrevious, fromTwoBack)
	}
	return dp[len(cost)]
}
