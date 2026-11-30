package main

func solveMemo(rows, cols int) int {
	memo := make([][]int, rows)
	for row := range memo {
		memo[row] = make([]int, cols)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(rows, cols, 0, 0, memo)
}

func memoHelper(rows, cols int, row, col int, memo [][]int) int {
	if row >= rows || col >= cols {
		return 0
	}
	if row == rows-1 && col == cols-1 {
		return 1
	}
	if memo[row][col] != -1 {
		return memo[row][col]
	}
	answer := memoHelper(rows, cols, row+1, col, memo) + memoHelper(rows, cols, row, col+1, memo)
	memo[row][col] = answer
	return answer
}
