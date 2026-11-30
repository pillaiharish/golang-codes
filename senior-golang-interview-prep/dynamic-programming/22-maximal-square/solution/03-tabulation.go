package main

func solveTabulated(matrix []string) int {
	rows, cols := len(matrix), len(matrix[0])
	dp := make([][]int, rows+1)
	for row := range dp {
		dp[row] = make([]int, cols+1)
	}
	best := 0
	for row := rows - 1; row >= 0; row-- {
		for col := cols - 1; col >= 0; col-- {
			if matrix[row][col] == '1' {
				dp[row][col] = 1 + minInt(dp[row+1][col], minInt(dp[row][col+1], dp[row+1][col+1]))
				best = maxInt(best, dp[row][col])
			}
		}
	}
	return best * best
}
