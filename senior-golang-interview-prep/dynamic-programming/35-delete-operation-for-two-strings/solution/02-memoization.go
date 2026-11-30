package main

func solveMemo(a, b string) int {
	memo := make([][]int, len(a)+1)
	for row := range memo {
		memo[row] = make([]int, len(b)+1)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(a, b, 0, 0, memo)
}

func memoHelper(a, b string, firstIndex, secondIndex int, memo [][]int) int {
	if firstIndex == len(a) {
		return len(b) - secondIndex
	}
	if secondIndex == len(b) {
		return len(a) - firstIndex
	}
	if memo[firstIndex][secondIndex] != -1 {
		return memo[firstIndex][secondIndex]
	}
	answer := 0
	if a[firstIndex] == b[secondIndex] {
		answer = memoHelper(a, b, firstIndex+1, secondIndex+1, memo)
	} else {
		answer = 1 + minInt(memoHelper(a, b, firstIndex+1, secondIndex, memo), memoHelper(a, b, firstIndex, secondIndex+1, memo))
	}
	memo[firstIndex][secondIndex] = answer
	return answer
}
