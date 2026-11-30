package main

func solveTabulated(nums []int) int {
	n := len(nums)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return nums[0]
	}
	withoutLast := robRangeTabulated(nums, 0, n-1)
	withoutFirst := robRangeTabulated(nums, 1, n)
	return maxInt(withoutLast, withoutFirst)
}

func robRangeTabulated(nums []int, start, end int) int {
	count := end - start
	dp := make([]int, count+1)
	if count == 0 {
		return 0
	}
	dp[1] = nums[start]
	for used := 2; used <= count; used++ {
		skip := dp[used-1]
		take := nums[start+used-1] + dp[used-2]
		dp[used] = maxInt(skip, take)
	}
	return dp[count]
}
