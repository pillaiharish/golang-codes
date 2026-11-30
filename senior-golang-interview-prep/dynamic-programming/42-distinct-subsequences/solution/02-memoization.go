package main

func solveMemo(s, t string) int {
	memo := make([][]int, len(s)+1)
	for row := range memo {
		memo[row] = make([]int, len(t)+1)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(s, t, 0, 0, memo)
}

func memoHelper(s, t string, firstIndex, secondIndex int, memo [][]int) int {
	if secondIndex == len(t) {
		return 1
	}
	if len(s)-firstIndex < len(t)-secondIndex {
		return 0
	}
	if memo[firstIndex][secondIndex] != -1 {
		return memo[firstIndex][secondIndex]
	}
	answer := memoHelper(s, t, firstIndex+1, secondIndex, memo)
	if s[firstIndex] == t[secondIndex] {
		answer += memoHelper(s, t, firstIndex+1, secondIndex+1, memo)
	}
	memo[firstIndex][secondIndex] = answer
	return answer
}
