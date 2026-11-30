package main

func solveRecursive(a, b, s string) bool {
	if len(a)+len(b) != len(s) {
		return false
	}
	return recurse(a, b, s, 0, 0)
}

func recurse(a, b, s string, firstIndex, secondIndex int) bool {
	if firstIndex+secondIndex == len(s) {
		return true
	}
	answer := (firstIndex < len(a) && a[firstIndex] == s[firstIndex+secondIndex] && recurse(a, b, s, firstIndex+1, secondIndex)) || (secondIndex < len(b) && b[secondIndex] == s[firstIndex+secondIndex] && recurse(a, b, s, firstIndex, secondIndex+1))
	return answer
}
