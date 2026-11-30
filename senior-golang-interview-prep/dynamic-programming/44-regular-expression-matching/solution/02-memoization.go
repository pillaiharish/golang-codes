package main

func solveMemo(s, p string) bool {
	memo := make(map[[2]int]bool)
	return memoHelper(s, p, 0, 0, memo)
}

func memoHelper(s, p string, firstIndex, secondIndex int, memo map[[2]int]bool) bool {
	if secondIndex == len(p) {
		return firstIndex == len(s)
	}
	key := [2]int{firstIndex, secondIndex}
	if answer, ok := memo[key]; ok {
		return answer
	}
	matched := firstIndex < len(s) && (p[secondIndex] == '.' || p[secondIndex] == s[firstIndex])
	answer := false
	if secondIndex+1 < len(p) && p[secondIndex+1] == '*' {
		answer = memoHelper(s, p, firstIndex, secondIndex+2, memo) || (matched && memoHelper(s, p, firstIndex+1, secondIndex, memo))
	} else {
		answer = matched && memoHelper(s, p, firstIndex+1, secondIndex+1, memo)
	}
	memo[key] = answer
	return answer
}
