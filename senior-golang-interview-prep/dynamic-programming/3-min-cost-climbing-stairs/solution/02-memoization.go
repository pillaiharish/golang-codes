package main

func solveMemo(cost []int) int {
	memo := make([]int, len(cost)+1)
	for index := range memo {
		memo[index] = -1
	}
	return climbMemoHelper(cost, len(cost), memo)
}

func climbMemoHelper(cost []int, step int, memo []int) int {
	if step <= 1 {
		return 0
	}
	if memo[step] != -1 {
		return memo[step]
	}
	fromPrevious := climbMemoHelper(cost, step-1, memo) + cost[step-1]
	fromTwoBack := climbMemoHelper(cost, step-2, memo) + cost[step-2]
	memo[step] = minInt(fromPrevious, fromTwoBack)
	return memo[step]
}
