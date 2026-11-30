package main

func solveOptimized(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return nums[0]
	}
	withoutLast := robRangeOptimized(nums, 0, n-1)
	withoutFirst := robRangeOptimized(nums, 1, n)
	return maxInt(withoutLast, withoutFirst)
}

func robRangeOptimized(nums []int, start, end int) int {
	prev2, prev1 := 0, 0
	for index := start; index < end; index++ {
		skip := prev1
		take := nums[index] + prev2
		current := maxInt(skip, take)
		prev2 = prev1
		prev1 = current
	}
	return prev1
}
