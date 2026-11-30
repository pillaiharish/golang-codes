package main

func solveOptimized(cost []int) int {
	prev2, prev1 := 0, 0
	for step := 2; step <= len(cost); step++ {
		fromPrevious := prev1 + cost[step-1]
		fromTwoBack := prev2 + cost[step-2]
		current := minInt(fromPrevious, fromTwoBack)
		prev2 = prev1
		prev1 = current
	}
	return prev1
}
