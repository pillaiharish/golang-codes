package main

func solveRecursive(envelopes [][]int) int {
	items := ordered(envelopes)
	return recurse(items, 0, -1)
}

func recurse(items [][]int, index, previous int) int {
	if index == len(items) {
		return 0
	}
	answer := recurse(items, index+1, previous)
	if previous < 0 || (items[previous][0] < items[index][0] && items[previous][1] < items[index][1]) {
		answer = maxInt(answer, 1+recurse(items, index+1, index))
	}
	return answer
}
