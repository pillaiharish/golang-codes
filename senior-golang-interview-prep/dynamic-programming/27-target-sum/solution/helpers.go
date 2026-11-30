package main

func subsetTarget(nums []int, target int) int {
	s := 0
	for _, value := range nums {
		s += value
	}
	if target < -s || target > s || (s+target)%2 != 0 {
		return -1
	}
	return (s + target) / 2
}
