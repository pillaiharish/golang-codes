package main

func solveRecursive(nums []int) bool {
	target := half(nums)
	if target < 0 {
		return false
	}
	return recurse(nums, 0, target)
}

func recurse(nums []int, index, left int) bool {
	if left == 0 {
		return true
	}
	if index == len(nums) {
		return false
	}
	answer := recurse(nums, index+1, left) || (nums[index] <= left && recurse(nums, index+1, left-nums[index]))
	return answer
}
