package main

func solveMemo(nums []int) int {
	memo := make([]int, len(nums)+1)
	for index := range memo {
		memo[index] = -1
	}
	return robMemoHelper(nums, len(nums), memo)
}

func robMemoHelper(nums []int, count int, memo []int) int {
	if count == 0 {
		return 0
	}
	if count == 1 {
		return nums[0]
	}
	if memo[count] != -1 {
		return memo[count]
	}
	skip := robMemoHelper(nums, count-1, memo)
	take := nums[count-1] + robMemoHelper(nums, count-2, memo)
	memo[count] = maxInt(skip, take)
	return memo[count]
}
