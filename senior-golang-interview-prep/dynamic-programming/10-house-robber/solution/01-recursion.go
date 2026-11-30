package main

func solveRecursive(nums []int) int { return robRecursive(nums, len(nums)) }

func robRecursive(nums []int, count int) int {
	if count == 0 {
		return 0
	}
	if count == 1 {
		return nums[0]
	}
	skip := robRecursive(nums, count-1)
	take := nums[count-1] + robRecursive(nums, count-2)
	return maxInt(skip, take)
}
