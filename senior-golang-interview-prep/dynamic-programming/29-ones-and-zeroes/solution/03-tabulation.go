package main

func solveTabulated(strs []string, m, n int) int {
	items := costs(strs)
	dp := make([][][]int, len(items)+1)
	for index := range dp {
		dp[index] = make([][]int, m+1)
		for z := range dp[index] {
			dp[index][z] = make([]int, n+1)
		}
	}
	for index, value := range items {
		for z := 0; z <= m; z++ {
			for o := 0; o <= n; o++ {
				dp[index+1][z][o] = dp[index][z][o]
				if value.zeros <= z && value.ones <= o {
					dp[index+1][z][o] = maxInt(dp[index+1][z][o], 1+dp[index][z-value.zeros][o-value.ones])
				}
			}
		}
	}
	return dp[len(items)][m][n]
}
