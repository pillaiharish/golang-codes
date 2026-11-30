package main

func points(nums []int) []int {
	largest := 0
	for _, number := range nums {
		largest = maxInt(largest, number)
	}
	out := make([]int, largest+1)
	for _, number := range nums {
		out[number] += number
	}
	return out
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
