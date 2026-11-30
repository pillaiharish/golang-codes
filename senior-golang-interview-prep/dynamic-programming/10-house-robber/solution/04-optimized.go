package main

func solveOptimized(nums []int) int {
	prev2, prev1 := 0, 0
	for _, money := range nums {
		skip := prev1
		take := money + prev2
		current := maxInt(skip, take)
		prev2 = prev1
		prev1 = current
	}
	return prev1
}
