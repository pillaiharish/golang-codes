package main

func solveRecursive(cost []int) int {
	return climbRecursive(cost, len(cost))
}

func climbRecursive(cost []int, step int) int {
	if step <= 1 {
		return 0
	}
	fromPrevious := climbRecursive(cost, step-1) + cost[step-1]
	fromTwoBack := climbRecursive(cost, step-2) + cost[step-2]
	return minInt(fromPrevious, fromTwoBack)
}
