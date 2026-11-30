package main

func solveRecursive(matrix []string) int {
	rows, cols := len(matrix), len(matrix[0])
	best := 0
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			best = maxInt(best, recurse(matrix, rows, cols, row, col))
		}
	}
	return best * best
}

func recurse(matrix []string, rows, cols int, row, col int) int {
	if row >= rows || col >= cols || matrix[row][col] == '0' {
		return 0
	}
	answer := 1 + minInt(recurse(matrix, rows, cols, row+1, col), minInt(recurse(matrix, rows, cols, row, col+1), recurse(matrix, rows, cols, row+1, col+1)))
	return answer
}
