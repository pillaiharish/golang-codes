package main

func solveOptimized(stones []int) int {
	s := total(stones)
	target := s / 2
	dp := make([]int, target+1)
	for _, value := range stones {
		for a := target; a >= value; a-- {
			dp[a] = maxInt(dp[a], value+dp[a-value])
		}
	}
	return s - 2*dp[target]
}
