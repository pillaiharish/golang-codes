package main

func solveRecursive(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	return recurse(grid, rows, cols, 0, 0)
}

func recurse(grid [][]int, rows, cols int, row, col int) int {
	if row == rows-1 && col == cols-1 {
		return maxInt(1, 1-grid[row][col])
	}
	next := int(^uint(0) >> 1)
	if row+1 < rows {
		next = minInt(next, recurse(grid, rows, cols, row+1, col))
	}
	if col+1 < cols {
		next = minInt(next, recurse(grid, rows, cols, row, col+1))
	}
	answer := maxInt(1, next-grid[row][col])
	return answer
}
