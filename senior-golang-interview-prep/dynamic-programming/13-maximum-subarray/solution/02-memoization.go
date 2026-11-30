package main

func solveMemo(nums []int) int {
	memo := make(map[int]int)
	best := nums[0]
	for index := range nums {
		best = maxInt(best, memoHelper(nums, index, memo))
	}
	return best
}

func memoHelper(nums []int, index int, memo map[int]int) int {
	if index == 0 {
		return nums[0]
	}
	if answer, ok := memo[index]; ok {
		return answer
	}
	answer := maxInt(nums[index], memoHelper(nums, index-1, memo)+nums[index])
	memo[index] = answer
	return answer
}
