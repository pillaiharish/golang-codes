package main

func solveRecursive(a, b string) int {
	sa, sb := suffixSums(a), suffixSums(b)
	return recurse(a, b, sa, sb, 0, 0)
}

func recurse(a, b string, sa, sb []int, firstIndex, secondIndex int) int {
	if firstIndex == len(a) {
		return sb[secondIndex]
	}
	if secondIndex == len(b) {
		return sa[firstIndex]
	}
	answer := 0
	if a[firstIndex] == b[secondIndex] {
		answer = recurse(a, b, sa, sb, firstIndex+1, secondIndex+1)
	} else {
		answer = minInt(int(a[firstIndex])+recurse(a, b, sa, sb, firstIndex+1, secondIndex), int(b[secondIndex])+recurse(a, b, sa, sb, firstIndex, secondIndex+1))
	}
	return answer
}
