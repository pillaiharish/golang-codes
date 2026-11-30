package main

func solveRecursive(n int) int {
	return recurse(n)
}

func recurse(k int) int {
	if k < 2 {
		return 0
	}
	best := 0
	for otherIndex := 1; otherIndex < k; otherIndex++ {
		best = maxInt(best, otherIndex*maxInt(k-otherIndex, recurse(k-otherIndex)))
	}
	return best
}
