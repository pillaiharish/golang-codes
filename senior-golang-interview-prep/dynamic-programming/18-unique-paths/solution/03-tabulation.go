package main

func solveTabulated(rows, cols int) int {
	dp := make([][]int, rows)
	for row := range dp {
		dp[row] = make([]int, cols)
		for col := range dp[row] {
			if row == 0 || col == 0 {
				dp[row][col] = 1
			} else {
				dp[row][col] = dp[row-1][col] + dp[row][col-1]
			}
		}
	}
	return dp[rows-1][cols-1]
}
