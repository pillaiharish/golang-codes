package main

func solveMemo(matrix []string) int {
	rows, cols := len(matrix), len(matrix[0])
	memo := make([][]int, rows)
	for row := range memo {
		memo[row] = make([]int, cols)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	best := 0
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			best = maxInt(best, memoHelper(matrix, rows, cols, row, col, memo))
		}
	}
	return best * best
}

func memoHelper(matrix []string, rows, cols int, row, col int, memo [][]int) int {
	if row >= rows || col >= cols || matrix[row][col] == '0' {
		return 0
	}
	if memo[row][col] != -1 {
		return memo[row][col]
	}
	answer := 1 + minInt(memoHelper(matrix, rows, cols, row+1, col, memo), minInt(memoHelper(matrix, rows, cols, row, col+1, memo), memoHelper(matrix, rows, cols, row+1, col+1, memo)))
	memo[row][col] = answer
	return answer
}
