package main

func solveRecursive(rows, cols int) int {
	return recurse(rows, cols, 0, 0)
}

func recurse(rows, cols int, row, col int) int {
	if row >= rows || col >= cols {
		return 0
	}
	if row == rows-1 && col == cols-1 {
		return 1
	}
	answer := recurse(rows, cols, row+1, col) + recurse(rows, cols, row, col+1)
	return answer
}
