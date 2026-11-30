package main

func solveOptimized(rows, cols int) int {
	dp := make([]int, cols)
	dp[0] = 1
	for row := 0; row < rows; row++ {
		for col := 1; col < cols; col++ {
			dp[col] += dp[col-1]
		}
	}
	return dp[cols-1]
}
