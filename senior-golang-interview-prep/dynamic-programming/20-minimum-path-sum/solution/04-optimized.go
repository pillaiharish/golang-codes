package main

func solveOptimized(grid [][]int) int {
	dp := make([]int, len(grid[0]))
	for rowIndex, row := range grid {
		for col, value := range row {
			switch {
			case rowIndex == 0 && col == 0:
				dp[col] = value
			case rowIndex == 0:
				dp[col] = dp[col-1] + value
			case col == 0:
				dp[col] += value
			default:
				dp[col] = minInt(dp[col], dp[col-1]) + value
			}
		}
	}
	return dp[len(dp)-1]
}
