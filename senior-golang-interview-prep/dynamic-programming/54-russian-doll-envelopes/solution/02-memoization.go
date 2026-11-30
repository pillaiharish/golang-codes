package main

func solveMemo(envelopes [][]int) int {
	items := ordered(envelopes)
	memo := make(map[[2]int]int)
	return memoHelper(items, 0, -1, memo)
}

func memoHelper(items [][]int, index, previous int, memo map[[2]int]int) int {
	if index == len(items) {
		return 0
	}
	key := [2]int{index, previous}
	if answer, ok := memo[key]; ok {
		return answer
	}
	answer := memoHelper(items, index+1, previous, memo)
	if previous < 0 || (items[previous][0] < items[index][0] && items[previous][1] < items[index][1]) {
		answer = maxInt(answer, 1+memoHelper(items, index+1, index, memo))
	}
	memo[key] = answer
	return answer
}
