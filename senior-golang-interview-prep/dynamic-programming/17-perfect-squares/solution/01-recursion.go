package main

func solveRecursive(n int) int {
	return recurse(n)
}

func recurse(a int) int {
	if a == 0 {
		return 0
	}
	best := a
	for q := 1; q*q <= a; q++ {
		best = minInt(best, 1+recurse(a-q*q))
	}
	return best
}
