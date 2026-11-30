package main

func solveTabulated(n int) int {
	if n == 0 {
		return 0
	}
	if n <= 2 {
		return 1
	}
	dp := make([]int, n+1)
	dp[0] = 0
	dp[1] = 1
	dp[2] = 1
	for index := 3; index <= n; index++ {
		dp[index] = dp[index-1] + dp[index-2] + dp[index-3]
	}
	return dp[n]
}
