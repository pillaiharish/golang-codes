package main

func solveMemo(nums []int, target int) int {
	memo := make([]int, target+1)
	for position := range memo {
		memo[position] = -1
	}
	return memoHelper(nums, target, memo)
}

func memoHelper(nums []int, a int, memo []int) int {
	if a == 0 {
		return 1
	}
	if memo[a] != -1 {
		return memo[a]
	}
	answer := 0
	for _, value := range nums {
		if value <= a {
			answer += memoHelper(nums, a-value, memo)
		}
	}
	memo[a] = answer
	return answer
}
