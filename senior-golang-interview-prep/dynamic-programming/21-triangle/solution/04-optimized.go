package main

func solveOptimized(triangle [][]int) int {
	dp := append([]int(nil), triangle[len(triangle)-1]...)
	for row := len(triangle) - 2; row >= 0; row-- {
		for col := 0; col <= row; col++ {
			dp[col] = triangle[row][col] + minInt(dp[col], dp[col+1])
		}
	}
	return dp[0]
}
