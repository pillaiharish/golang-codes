package main

func solveMemo(nums []int, target int) int {
	memo := make(map[[2]int]int)
	return memoHelper(nums, target, 0, 0, memo)
}

func memoHelper(nums []int, target int, index, total int, memo map[[2]int]int) int {
	if index == len(nums) {
		if total == target {
			return 1
		}
		return 0
	}
	key := [2]int{index, total}
	if answer, ok := memo[key]; ok {
		return answer
	}
	answer := memoHelper(nums, target, index+1, total+nums[index], memo) + memoHelper(nums, target, index+1, total-nums[index], memo)
	memo[key] = answer
	return answer
}
