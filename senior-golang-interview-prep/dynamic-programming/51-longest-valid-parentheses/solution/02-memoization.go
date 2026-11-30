package main

func solveMemo(s string) int {
	memo := make([]int, len(s))
	for position := range memo {
		memo[position] = -1
	}
	best := 0
	for index := range s {
		best = maxInt(best, memoHelper(s, index, memo))
	}
	return best
}

func memoHelper(s string, index int, memo []int) int {
	if index < 0 || s[index] == '(' {
		return 0
	}
	if memo[index] != -1 {
		return memo[index]
	}
	previous := memoHelper(s, index-1, memo)
	opening := index - previous - 1
	answer := 0
	if opening >= 0 && s[opening] == '(' {
		answer = previous + 2 + memoHelper(s, opening-1, memo)
	}
	memo[index] = answer
	return answer
}
