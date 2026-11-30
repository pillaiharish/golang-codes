package main

func solveRecursive(s string) int {
	return recurse(s, 0, len(s)-1)
}

func recurse(s string, left, right int) int {
	if left > right {
		return 0
	}
	if left == right {
		return 1
	}
	answer := 0
	if s[left] == s[right] {
		answer = 2 + recurse(s, left+1, right-1)
	} else {
		answer = maxInt(recurse(s, left+1, right), recurse(s, left, right-1))
	}
	return answer
}
