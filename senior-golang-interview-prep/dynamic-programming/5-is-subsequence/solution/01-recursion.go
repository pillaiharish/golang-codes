package main

func solveRecursive(s, t string) bool {
	return recurse(s, t, 0, 0)
}

func recurse(s, t string, index, otherIndex int) bool {
	if index == len(s) {
		return true
	}
	if otherIndex == len(t) {
		return false
	}
	answer := recurse(s, t, index, otherIndex+1) || (s[index] == t[otherIndex] && recurse(s, t, index+1, otherIndex+1))
	return answer
}
