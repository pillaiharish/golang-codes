package main

import "sort"

func solveOptimized(envelopes [][]int) int {
	items := ordered(envelopes)
	tails := []int{}
	for _, item := range items {
		index := sort.SearchInts(tails, item[1])
		if index == len(tails) {
			tails = append(tails, item[1])
		} else {
			tails[index] = item[1]
		}
	}
	return len(tails)
}
