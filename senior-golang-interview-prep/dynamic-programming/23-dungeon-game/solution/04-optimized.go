package main

func solveOptimized(grid [][]int) int {
	cols := len(grid[0])
	dp := make([]int, cols+1)
	for col := range dp {
		dp[col] = int(^uint(0) >> 1)
	}
	dp[cols-1] = 1
	for row := len(grid) - 1; row >= 0; row-- {
		for col := cols - 1; col >= 0; col-- {
			dp[col] = maxInt(1, minInt(dp[col], dp[col+1])-grid[row][col])
		}
	}
	return dp[0]
}
