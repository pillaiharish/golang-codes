package main

func solveRecursive(s, p string) bool {
	return recurse(s, p, 0, 0)
}

func recurse(s, p string, firstIndex, secondIndex int) bool {
	if secondIndex == len(p) {
		return firstIndex == len(s)
	}
	matched := firstIndex < len(s) && (p[secondIndex] == '.' || p[secondIndex] == s[firstIndex])
	answer := false
	if secondIndex+1 < len(p) && p[secondIndex+1] == '*' {
		answer = recurse(s, p, firstIndex, secondIndex+2) || (matched && recurse(s, p, firstIndex+1, secondIndex))
	} else {
		answer = matched && recurse(s, p, firstIndex+1, secondIndex+1)
	}
	return answer
}
