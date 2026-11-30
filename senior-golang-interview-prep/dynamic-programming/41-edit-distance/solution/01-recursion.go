package main

func solveRecursive(a, b string) int {
	return recurse(a, b, 0, 0)
}

func recurse(a, b string, firstIndex, secondIndex int) int {
	if firstIndex == len(a) {
		return len(b) - secondIndex
	}
	if secondIndex == len(b) {
		return len(a) - firstIndex
	}
	answer := 0
	if a[firstIndex] == b[secondIndex] {
		answer = recurse(a, b, firstIndex+1, secondIndex+1)
	} else {
		deleteCost := recurse(a, b, firstIndex+1, secondIndex)
		insertCost := recurse(a, b, firstIndex, secondIndex+1)
		replaceCost := recurse(a, b, firstIndex+1, secondIndex+1)
		answer = 1 + minInt(deleteCost, minInt(insertCost, replaceCost))
	}
	return answer
}
