package main

func solveOptimized(matrix []string) int {
	cols := len(matrix[0])
	dp := make([]int, cols+1)
	best := 0
	for row := len(matrix) - 1; row >= 0; row-- {
		diagonal := 0
		for col := cols - 1; col >= 0; col-- {
			below := dp[col]
			if matrix[row][col] == '1' {
				dp[col] = 1 + minInt(dp[col], minInt(dp[col+1], diagonal))
				best = maxInt(best, dp[col])
			} else {
				dp[col] = 0
			}
			diagonal = below
		}
	}
	return best * best
}
