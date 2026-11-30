package main

func solveTabulated(stones []int) int {
	s := total(stones)
	target := s / 2
	dp := make([][]int, len(stones)+1)
	for index := range dp {
		dp[index] = make([]int, target+1)
	}
	for index, value := range stones {
		for a := 0; a <= target; a++ {
			dp[index+1][a] = dp[index][a]
			if value <= a {
				dp[index+1][a] = maxInt(dp[index+1][a], value+dp[index][a-value])
			}
		}
	}
	return s - 2*dp[len(stones)][target]
}
