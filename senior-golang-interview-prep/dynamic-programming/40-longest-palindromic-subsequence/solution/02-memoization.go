package main

func solveMemo(s string) int {
	memo := make([][]int, len(s))
	for row := range memo {
		memo[row] = make([]int, len(s))
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(s, 0, len(s)-1, memo)
}

func memoHelper(s string, left, right int, memo [][]int) int {
	if left > right {
		return 0
	}
	if left == right {
		return 1
	}
	if memo[left][right] != -1 {
		return memo[left][right]
	}
	answer := 0
	if s[left] == s[right] {
		answer = 2 + memoHelper(s, left+1, right-1, memo)
	} else {
		answer = maxInt(memoHelper(s, left+1, right, memo), memoHelper(s, left, right-1, memo))
	}
	memo[left][right] = answer
	return answer
}
