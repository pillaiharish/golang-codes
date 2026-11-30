package main

func solveRecursive(nums []int, target int) int {
	return recurse(nums, target, 0, 0)
}

func recurse(nums []int, target int, index, total int) int {
	if index == len(nums) {
		if total == target {
			return 1
		}
		return 0
	}
	answer := recurse(nums, target, index+1, total+nums[index]) + recurse(nums, target, index+1, total-nums[index])
	return answer
}
