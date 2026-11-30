package main

func half(nums []int) int {
	s := 0
	for _, value := range nums {
		s += value
	}
	if s%2 != 0 {
		return -1
	}
	return s / 2
}
