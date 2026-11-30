package main

func solveRecursive(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	return recurse(grid, rows, cols, 0, 0)
}

func recurse(grid [][]int, rows, cols int, row, col int) int {
	if row >= rows || col >= cols || grid[row][col] == 1 {
		return 0
	}
	if row == rows-1 && col == cols-1 {
		return 1
	}
	answer := recurse(grid, rows, cols, row+1, col) + recurse(grid, rows, cols, row, col+1)
	return answer
}
