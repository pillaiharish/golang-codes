package main

func solveRecursive(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return nums[0]
	}
	withoutLast := robRangeRecursive(nums, 0, n-1)
	withoutFirst := robRangeRecursive(nums, 1, n)
	return maxInt(withoutLast, withoutFirst)
}

func robRangeRecursive(nums []int, index, end int) int {
	if index >= end {
		return 0
	}
	skip := robRangeRecursive(nums, index+1, end)
	take := nums[index] + robRangeRecursive(nums, index+2, end)
	return maxInt(skip, take)
}
