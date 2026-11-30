package main

import "sort"

func solveTabulated(matrix [][]int) int {
	rows, cols := len(matrix), len(matrix[0])
	cells := make([]cell, 0, rows*cols)
	dp := make([][]int, rows)
	for row := 0; row < rows; row++ {
		dp[row] = make([]int, cols)
		for col := 0; col < cols; col++ {
			cells = append(cells, cell{row, col})
		}
	}
	sort.Slice(cells, func(index, otherIndex int) bool {
		a, b := cells[index], cells[otherIndex]
		return matrix[a.row][a.col] > matrix[b.row][b.col]
	})
	answer := 0
	for _, value := range cells {
		dp[value.row][value.col] = 1
		for _, d := range directions {
			nr, nc := value.row+d[0], value.col+d[1]
			if inside(nr, nc, rows, cols) && matrix[nr][nc] > matrix[value.row][value.col] {
				dp[value.row][value.col] = maxInt(dp[value.row][value.col], 1+dp[nr][nc])
			}
		}
		answer = maxInt(answer, dp[value.row][value.col])
	}
	return answer
}
