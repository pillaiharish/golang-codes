package main

func solveMemo(triangle [][]int) int {
	memo := make([][]int, len(triangle))
	computed := make([][]bool, len(triangle))
	for row := range memo {
		memo[row] = make([]int, len(triangle[row]))
		computed[row] = make([]bool, len(triangle[row]))
	}
	return memoHelper(triangle, 0, 0, memo, computed)
}

func memoHelper(triangle [][]int, row, col int, memo [][]int, computed [][]bool) int {
	if row == len(triangle)-1 {
		return triangle[row][col]
	}
	if computed[row][col] {
		return memo[row][col]
	}
	answer := triangle[row][col] + minInt(memoHelper(triangle, row+1, col, memo, computed), memoHelper(triangle, row+1, col+1, memo, computed))
	memo[row][col] = answer
	computed[row][col] = true
	return answer
}
