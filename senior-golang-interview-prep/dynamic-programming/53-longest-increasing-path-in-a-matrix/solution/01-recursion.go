package main

func solveRecursive(matrix [][]int) int {
	rows, cols := len(matrix), len(matrix[0])
	answer := 0
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			answer = maxInt(answer, recurse(matrix, rows, cols, row, col))
		}
	}
	return answer
}

func recurse(matrix [][]int, rows, cols int, row, col int) int {
	best := 1
	for _, d := range directions {
		nr, nc := row+d[0], col+d[1]
		if inside(nr, nc, rows, cols) && matrix[nr][nc] > matrix[row][col] {
			best = maxInt(best, 1+recurse(matrix, rows, cols, nr, nc))
		}
	}
	return best
}
