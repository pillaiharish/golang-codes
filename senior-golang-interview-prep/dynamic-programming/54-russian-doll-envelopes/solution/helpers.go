package main

import "sort"

func ordered(envelopes [][]int) [][]int {
	out := append([][]int(nil), envelopes...)
	sort.Slice(out, func(index, otherIndex int) bool {
		if out[index][0] == out[otherIndex][0] {
			return out[index][1] > out[otherIndex][1]
		}
		return out[index][0] < out[otherIndex][0]
	})
	return out
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
