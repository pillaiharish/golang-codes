package main

import "sort"

type job struct{ start, end, profit int }

func prepare(start, end, profit []int) ([]job, []int) {
	jobs := make([]job, len(start))
	for index := range jobs {
		jobs[index] = job{start[index], end[index], profit[index]}
	}
	sort.Slice(jobs, func(index, otherIndex int) bool { return jobs[index].start < jobs[otherIndex].start })
	next := make([]int, len(jobs))
	for index := range jobs {
		next[index] = index + 1 + sort.Search(len(jobs)-index-1, func(offset int) bool { return jobs[index+1+offset].start >= jobs[index].end })
	}
	return jobs, next
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
