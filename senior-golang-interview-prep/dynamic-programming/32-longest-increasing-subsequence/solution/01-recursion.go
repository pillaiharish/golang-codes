package main

func solveRecursive(nums []int) int {
	answer := 0
	for index := range nums {
		answer = maxInt(answer, lisEndingRecursive(nums, index))
	}
	return answer
}

func lisEndingRecursive(nums []int, index int) int {
	longest := 1
	for previous := 0; previous < index; previous++ {
		if nums[previous] < nums[index] {
			candidate := 1 + lisEndingRecursive(nums, previous)
			longest = maxInt(longest, candidate)
		}
	}
	return longest
}
