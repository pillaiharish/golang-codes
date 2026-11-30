package main

func solveOptimized(nums []int) int {
	ending, best := nums[0], nums[0]
	for _, value := range nums[1:] {
		ending = maxInt(value, ending+value)
		best = maxInt(best, ending)
	}
	return best
}
