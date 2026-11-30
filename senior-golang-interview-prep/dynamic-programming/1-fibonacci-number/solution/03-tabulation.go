package main

func solveTabulated(n int) int {
	if n <= 1 {
		return n
	}
	dp := make([]int, n+1)
	dp[0] = 0
	dp[1] = 1
	for index := 2; index <= n; index++ {
		dp[index] = dp[index-1] + dp[index-2]
	}
	return dp[n]
}
