package main

func solveOptimized(nums []int) int {
	earnedPoints := points(nums)
	a, b := 0, 0
	for _, value := range earnedPoints {
		a, b = b, maxInt(b, a+value)
	}
	return b
}
