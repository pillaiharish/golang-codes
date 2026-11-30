package main

func solveTabulated(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	inf := int(^uint(0) >> 1)
	dp := make([][]int, rows+1)
	for row := range dp {
		dp[row] = make([]int, cols+1)
		for col := range dp[row] {
			dp[row][col] = inf
		}
	}
	dp[rows][cols-1], dp[rows-1][cols] = 1, 1
	for row := rows - 1; row >= 0; row-- {
		for col := cols - 1; col >= 0; col-- {
			dp[row][col] = maxInt(1, minInt(dp[row+1][col], dp[row][col+1])-grid[row][col])
		}
	}
	return dp[0][0]
}
