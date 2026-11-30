package main

func solveRecursive(rows int) [][]int {
	result := make([][]int, rows)
	for row := range result {
		result[row] = make([]int, row+1)
		for col := range result[row] {
			result[row][col] = recurse(row, col)
		}
	}
	return result
}

func recurse(row, col int) int {
	if col == 0 || col == row {
		return 1
	}
	answer := recurse(row-1, col-1) + recurse(row-1, col)
	return answer
}
