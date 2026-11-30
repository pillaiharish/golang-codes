package main

func solveRecursive(nums []int) int {
	balloons := padded(nums)
	return recurse(balloons, 0, len(balloons)-1)
}

func recurse(balloons []int, left, right int) int {
	if right-left < 2 {
		return 0
	}
	best := 0
	for last := left + 1; last < right; last++ {
		best = maxInt(best, recurse(balloons, left, last)+balloons[left]*balloons[last]*balloons[right]+recurse(balloons, last, right))
	}
	return best
}
