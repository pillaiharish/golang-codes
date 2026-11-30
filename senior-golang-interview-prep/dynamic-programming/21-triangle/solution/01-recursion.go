package main

func solveRecursive(triangle [][]int) int {
	return recurse(triangle, 0, 0)
}

func recurse(triangle [][]int, row, col int) int {
	if row == len(triangle)-1 {
		return triangle[row][col]
	}
	answer := triangle[row][col] + minInt(recurse(triangle, row+1, col), recurse(triangle, row+1, col+1))
	return answer
}
