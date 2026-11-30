package main

import "sort"

func solveOptimized(nums []int) int {
	tails := make([]int, 0, len(nums))
	for _, value := range nums {
		index := sort.SearchInts(tails, value)
		if index == len(tails) {
			tails = append(tails, value)
		} else {
			tails[index] = value
		}
	}
	return len(tails)
}
