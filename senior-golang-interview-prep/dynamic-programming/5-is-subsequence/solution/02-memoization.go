package main

func solveMemo(s, t string) bool {
	memo := make(map[[2]int]bool)
	return memoHelper(s, t, 0, 0, memo)
}

func memoHelper(s, t string, index, otherIndex int, memo map[[2]int]bool) bool {
	if index == len(s) {
		return true
	}
	if otherIndex == len(t) {
		return false
	}
	key := [2]int{index, otherIndex}
	if answer, ok := memo[key]; ok {
		return answer
	}
	answer := memoHelper(s, t, index, otherIndex+1, memo) || (s[index] == t[otherIndex] && memoHelper(s, t, index+1, otherIndex+1, memo))
	memo[key] = answer
	return answer
}
