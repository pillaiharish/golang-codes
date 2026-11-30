package main

func solveMemo(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return nums[0]
	}
	withoutLast := robRangeMemo(nums, 0, n-1)
	withoutFirst := robRangeMemo(nums, 1, n)
	return maxInt(withoutLast, withoutFirst)
}

func robRangeMemo(nums []int, start, end int) int {
	memo := make([]int, len(nums))
	for index := range memo {
		memo[index] = -1
	}
	return robRangeMemoHelper(nums, start, end, memo)
}

func robRangeMemoHelper(nums []int, index, end int, memo []int) int {
	if index >= end {
		return 0
	}
	if memo[index] != -1 {
		return memo[index]
	}
	skip := robRangeMemoHelper(nums, index+1, end, memo)
	take := nums[index] + robRangeMemoHelper(nums, index+2, end, memo)
	memo[index] = maxInt(skip, take)
	return memo[index]
}
