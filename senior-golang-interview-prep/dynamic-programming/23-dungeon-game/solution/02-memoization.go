package main

func solveMemo(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	memo := make([][]int, rows)
	for row := range memo {
		memo[row] = make([]int, cols)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(grid, rows, cols, 0, 0, memo)
}

func memoHelper(grid [][]int, rows, cols int, row, col int, memo [][]int) int {
	if row == rows-1 && col == cols-1 {
		return maxInt(1, 1-grid[row][col])
	}
	if memo[row][col] != -1 {
		return memo[row][col]
	}
	next := int(^uint(0) >> 1)
	if row+1 < rows {
		next = minInt(next, memoHelper(grid, rows, cols, row+1, col, memo))
	}
	if col+1 < cols {
		next = minInt(next, memoHelper(grid, rows, cols, row, col+1, memo))
	}
	answer := maxInt(1, next-grid[row][col])
	memo[row][col] = answer
	return answer
}
