package main

func solveMemo(s string, words []string) bool {
	dict := dictionary(words)
	memo := make(map[int]bool)
	return memoHelper(s, dict, 0, memo)
}

func memoHelper(s string, dict map[string]bool, index int, memo map[int]bool) bool {
	if index == len(s) {
		return true
	}
	if answer, ok := memo[index]; ok {
		return answer
	}
	answer := false
	for otherIndex := index + 1; otherIndex <= len(s); otherIndex++ {
		if dict[s[index:otherIndex]] && memoHelper(s, dict, otherIndex, memo) {
			answer = true
			break
		}
	}
	memo[index] = answer
	return answer
}
