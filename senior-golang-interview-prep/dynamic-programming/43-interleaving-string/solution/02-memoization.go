package main

func solveMemo(a, b, s string) bool {
	if len(a)+len(b) != len(s) {
		return false
	}
	memo := make(map[[2]int]bool)
	return memoHelper(a, b, s, 0, 0, memo)
}

func memoHelper(a, b, s string, firstIndex, secondIndex int, memo map[[2]int]bool) bool {
	if firstIndex+secondIndex == len(s) {
		return true
	}
	key := [2]int{firstIndex, secondIndex}
	if answer, ok := memo[key]; ok {
		return answer
	}
	answer := (firstIndex < len(a) && a[firstIndex] == s[firstIndex+secondIndex] && memoHelper(a, b, s, firstIndex+1, secondIndex, memo)) || (secondIndex < len(b) && b[secondIndex] == s[firstIndex+secondIndex] && memoHelper(a, b, s, firstIndex, secondIndex+1, memo))
	memo[key] = answer
	return answer
}
