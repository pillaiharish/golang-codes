package main

func solveTabulated(triangle [][]int) int {
	cols := len(triangle)
	dp := make([][]int, cols)
	for row := cols - 1; row >= 0; row-- {
		dp[row] = append([]int(nil), triangle[row]...)
		if row+1 < cols {
			for col := range dp[row] {
				dp[row][col] += minInt(dp[row+1][col], dp[row+1][col+1])
			}
		}
	}
	return dp[0][0]
}
