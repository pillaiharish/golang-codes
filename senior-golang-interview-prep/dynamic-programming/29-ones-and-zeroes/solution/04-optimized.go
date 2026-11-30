package main

func solveOptimized(strs []string, m, n int) int {
	items := costs(strs)
	dp := make([][]int, m+1)
	for z := range dp {
		dp[z] = make([]int, n+1)
	}
	for _, value := range items {
		for z := m; z >= value.zeros; z-- {
			for o := n; o >= value.ones; o-- {
				dp[z][o] = maxInt(dp[z][o], 1+dp[z-value.zeros][o-value.ones])
			}
		}
	}
	return dp[m][n]
}
