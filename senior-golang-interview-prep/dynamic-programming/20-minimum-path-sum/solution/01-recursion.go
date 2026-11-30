package main

func solveRecursive(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	return recurse(grid, rows, cols, 0, 0)
}

func recurse(grid [][]int, rows, cols int, row, col int) int {
	if row == rows-1 && col == cols-1 {
		return grid[row][col]
	}
	best := int(^uint(0) >> 1)
	if row+1 < rows {
		best = minInt(best, recurse(grid, rows, cols, row+1, col))
	}
	if col+1 < cols {
		best = minInt(best, recurse(grid, rows, cols, row, col+1))
	}
	answer := grid[row][col] + best
	return answer
}
