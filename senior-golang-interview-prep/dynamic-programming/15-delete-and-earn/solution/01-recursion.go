package main

func solveRecursive(nums []int) int {
	earnedPoints := points(nums)
	return recurse(earnedPoints, 0)
}

func recurse(earnedPoints []int, value int) int {
	if value >= len(earnedPoints) {
		return 0
	}
	a := maxInt(recurse(earnedPoints, value+1), earnedPoints[value]+recurse(earnedPoints, value+2))
	return a
}
