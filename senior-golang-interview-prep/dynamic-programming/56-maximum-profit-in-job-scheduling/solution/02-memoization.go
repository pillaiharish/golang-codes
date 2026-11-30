package main

func solveMemo(start, end, profit []int) int {
	jobs, next := prepare(start, end, profit)
	memo := make([]int, len(jobs)+1)
	for position := range memo {
		memo[position] = -1
	}
	return memoHelper(jobs, next, 0, memo)
}

func memoHelper(jobs []job, next []int, index int, memo []int) int {
	if index == len(jobs) {
		return 0
	}
	if memo[index] != -1 {
		return memo[index]
	}
	answer := maxInt(memoHelper(jobs, next, index+1, memo), jobs[index].profit+memoHelper(jobs, next, next[index], memo))
	memo[index] = answer
	return answer
}
