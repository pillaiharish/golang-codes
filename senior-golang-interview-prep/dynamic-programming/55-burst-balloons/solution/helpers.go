package main

func padded(nums []int) []int {
	balloons := make([]int, len(nums)+2)
	balloons[0], balloons[len(balloons)-1] = 1, 1
	copy(balloons[1:], nums)
	return balloons
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
