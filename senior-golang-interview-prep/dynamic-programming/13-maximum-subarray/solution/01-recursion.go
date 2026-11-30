package main

func solveRecursive(nums []int) int {
	best := nums[0]
	for index := range nums {
		best = maxInt(best, recurse(nums, index))
	}
	return best
}

func recurse(nums []int, index int) int {
	if index == 0 {
		return nums[0]
	}
	answer := maxInt(nums[index], recurse(nums, index-1)+nums[index])
	return answer
}
