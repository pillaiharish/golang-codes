package main

func solveRecursive(s, p string) bool {
	return recurse(s, p, 0, 0)
}

func recurse(s, p string, firstIndex, secondIndex int) bool {
	if secondIndex == len(p) {
		return firstIndex == len(s)
	}
	answer := false
	if p[secondIndex] == '*' {
		answer = recurse(s, p, firstIndex, secondIndex+1) || (firstIndex < len(s) && recurse(s, p, firstIndex+1, secondIndex))
	} else {
		answer = firstIndex < len(s) && (p[secondIndex] == '?' || p[secondIndex] == s[firstIndex]) && recurse(s, p, firstIndex+1, secondIndex+1)
	}
	return answer
}
