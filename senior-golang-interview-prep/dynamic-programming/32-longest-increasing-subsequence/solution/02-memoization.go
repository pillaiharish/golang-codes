package main

func solveMemo(nums []int) int {
	memo := make([]int, len(nums))
	answer := 0
	for index := range nums {
		answer = maxInt(answer, lisEndingMemo(nums, index, memo))
	}
	return answer
}

func lisEndingMemo(nums []int, index int, memo []int) int {
	if memo[index] != 0 {
		return memo[index]
	}
	longest := 1
	for previous := 0; previous < index; previous++ {
		if nums[previous] < nums[index] {
			candidate := 1 + lisEndingMemo(nums, previous, memo)
			longest = maxInt(longest, candidate)
		}
	}
	memo[index] = longest
	return memo[index]
}
