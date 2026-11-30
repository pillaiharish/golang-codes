package main

func solveTabulated(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	dp := make([][]int, rows)
	for row := range dp {
		dp[row] = make([]int, cols)
		for col := 0; col < cols; col++ {
			switch {
			case row == 0 && col == 0:
				dp[row][col] = grid[row][col]
			case row == 0:
				dp[row][col] = dp[row][col-1] + grid[row][col]
			case col == 0:
				dp[row][col] = dp[row-1][col] + grid[row][col]
			default:
				dp[row][col] = minInt(dp[row-1][col], dp[row][col-1]) + grid[row][col]
			}
		}
	}
	return dp[rows-1][cols-1]
}
