package main

func solveMemo(matrix [][]int) int {
	rows, cols := len(matrix), len(matrix[0])
	memo := make([][]int, rows)
	for row := range memo {
		memo[row] = make([]int, cols)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	answer := 0
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			answer = maxInt(answer, memoHelper(matrix, rows, cols, row, col, memo))
		}
	}
	return answer
}

func memoHelper(matrix [][]int, rows, cols int, row, col int, memo [][]int) int {
	if memo[row][col] != -1 {
		return memo[row][col]
	}
	best := 1
	for _, d := range directions {
		nr, nc := row+d[0], col+d[1]
		if inside(nr, nc, rows, cols) && matrix[nr][nc] > matrix[row][col] {
			best = maxInt(best, 1+memoHelper(matrix, rows, cols, nr, nc, memo))
		}
	}
	memo[row][col] = best
	return best
}
