package main

func solveTabulated(rows int) [][]int {
	result := make([][]int, rows)
	for row := range result {
		result[row] = make([]int, row+1)
		result[row][0], result[row][row] = 1, 1
		for col := 1; col < row; col++ {
			result[row][col] = result[row-1][col-1] + result[row-1][col]
		}
	}
	return result
}
