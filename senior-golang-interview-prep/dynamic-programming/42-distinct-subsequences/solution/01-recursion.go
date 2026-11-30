package main

func solveRecursive(s, t string) int {
	return recurse(s, t, 0, 0)
}

func recurse(s, t string, firstIndex, secondIndex int) int {
	if secondIndex == len(t) {
		return 1
	}
	if len(s)-firstIndex < len(t)-secondIndex {
		return 0
	}
	answer := recurse(s, t, firstIndex+1, secondIndex)
	if s[firstIndex] == t[secondIndex] {
		answer += recurse(s, t, firstIndex+1, secondIndex+1)
	}
	return answer
}
