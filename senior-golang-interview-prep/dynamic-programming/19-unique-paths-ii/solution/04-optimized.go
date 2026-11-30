package main

import "math/big"

func solveOptimized(grid [][]int) int {
	cols := len(grid[0])
	dp := make([]big.Int, cols)
	dp[0].SetInt64(1)
	for _, row := range grid {
		for col, value := range row {
			if value == 1 {
				dp[col].SetInt64(0)
			} else if col > 0 {
				dp[col].Add(&dp[col], &dp[col-1])
			}
		}
	}
	return int(dp[cols-1].Int64())
}
