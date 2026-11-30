package main

func solveMemo(stones []int) int {
	s := total(stones)
	memo := make([][]int, len(stones)+1)
	for row := range memo {
		memo[row] = make([]int, s/2+1)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return s - 2*memoHelper(stones, 0, s/2, memo)
}

func memoHelper(stones []int, index, left int, memo [][]int) int {
	if index == len(stones) {
		return 0
	}
	if memo[index][left] != -1 {
		return memo[index][left]
	}
	answer := memoHelper(stones, index+1, left, memo)
	if stones[index] <= left {
		answer = maxInt(answer, stones[index]+memoHelper(stones, index+1, left-stones[index], memo))
	}
	memo[index][left] = answer
	return answer
}
