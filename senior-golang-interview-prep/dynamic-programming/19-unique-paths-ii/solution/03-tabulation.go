package main

import "math/big"

func solveTabulated(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	dp := make([][]big.Int, rows)
	for row := range dp {
		dp[row] = make([]big.Int, cols)
		for col := 0; col < cols; col++ {
			if grid[row][col] == 1 {
				continue
			}
			if row == 0 && col == 0 {
				dp[row][col].SetInt64(1)
				continue
			}
			if row > 0 {
				dp[row][col].Add(&dp[row][col], &dp[row-1][col])
			}
			if col > 0 {
				dp[row][col].Add(&dp[row][col], &dp[row][col-1])
			}
		}
	}
	return int(dp[rows-1][cols-1].Int64())
}
