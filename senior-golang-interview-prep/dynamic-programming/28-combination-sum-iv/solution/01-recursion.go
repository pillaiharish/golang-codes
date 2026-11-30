package main

func solveRecursive(nums []int, target int) int {
	return recurse(nums, target)
}

func recurse(nums []int, a int) int {
	if a == 0 {
		return 1
	}
	answer := 0
	for _, value := range nums {
		if value <= a {
			answer += recurse(nums, a-value)
		}
	}
	return answer
}
