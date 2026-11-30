package main

func solveMemo(n int) []int {
	memo := make([]int, n+1)
	for position := range memo {
		memo[position] = -1
	}
	out := make([]int, n+1)
	for index := range out {
		out[index] = memoHelper(index, memo)
	}
	return out
}

func memoHelper(value int, memo []int) int {
	if value == 0 {
		return 0
	}
	if memo[value] != -1 {
		return memo[value]
	}
	answer := memoHelper(value>>1, memo) + (value & 1)
	memo[value] = answer
	return answer
}
