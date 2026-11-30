package main

func solveTabulated(n int) int {
	dp := make([]int, n+1)
	for a := 1; a <= n; a++ {
		dp[a] = a
		for q := 1; q*q <= a; q++ {
			dp[a] = minInt(dp[a], 1+dp[a-q*q])
		}
	}
	return dp[n]
}
