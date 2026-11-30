package main

func solveRecursive(start, end, profit []int) int {
	jobs, next := prepare(start, end, profit)
	return recurse(jobs, next, 0)
}

func recurse(jobs []job, next []int, index int) int {
	if index == len(jobs) {
		return 0
	}
	answer := maxInt(recurse(jobs, next, index+1), jobs[index].profit+recurse(jobs, next, next[index]))
	return answer
}
