package main

func solveRecursive(a, b string) int {
	return recurse(a, b, 0, 0)
}

func recurse(a, b string, firstIndex, secondIndex int) int {
	if firstIndex == len(a) || secondIndex == len(b) {
		return 0
	}
	answer := 0
	if a[firstIndex] == b[secondIndex] {
		answer = 1 + recurse(a, b, firstIndex+1, secondIndex+1)
	} else {
		answer = maxInt(recurse(a, b, firstIndex+1, secondIndex), recurse(a, b, firstIndex, secondIndex+1))
	}
	return answer
}
