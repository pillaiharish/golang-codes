package main

func solveMemo(rows int) [][]int {
	memo := make([][]int, rows)
	for row := range memo {
		memo[row] = make([]int, rows)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	result := make([][]int, rows)
	for row := range result {
		result[row] = make([]int, row+1)
		for col := range result[row] {
			result[row][col] = memoHelper(row, col, memo)
		}
	}
	return result
}

func memoHelper(row, col int, memo [][]int) int {
	if col == 0 || col == row {
		return 1
	}
	if memo[row][col] != -1 {
		return memo[row][col]
	}
	answer := memoHelper(row-1, col-1, memo) + memoHelper(row-1, col, memo)
	memo[row][col] = answer
	return answer
}
