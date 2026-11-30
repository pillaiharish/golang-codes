package main

func solveMemo(nums []int) bool {
	target := half(nums)
	if target < 0 {
		return false
	}
	memo := make(map[[2]int]bool)
	return memoHelper(nums, 0, target, memo)
}

func memoHelper(nums []int, index, left int, memo map[[2]int]bool) bool {
	if left == 0 {
		return true
	}
	if index == len(nums) {
		return false
	}
	key := [2]int{index, left}
	if answer, ok := memo[key]; ok {
		return answer
	}
	answer := memoHelper(nums, index+1, left, memo) || (nums[index] <= left && memoHelper(nums, index+1, left-nums[index], memo))
	memo[key] = answer
	return answer
}
