package main

func solveTabulated(n int) int {
	dp := make([]int, n+1)
	for k := 2; k <= n; k++ {
		for otherIndex := 1; otherIndex < k; otherIndex++ {
			dp[k] = maxInt(dp[k], otherIndex*maxInt(k-otherIndex, dp[k-otherIndex]))
		}
	}
	return dp[n]
}
