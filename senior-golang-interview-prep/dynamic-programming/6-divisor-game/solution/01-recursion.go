package main

func solveRecursive(n int) bool {
	return recurse(n)
}

func recurse(k int) bool {
	if k <= 1 {
		return false
	}
	win := false
	for value := 1; value < k; value++ {
		if k%value == 0 && !recurse(k-value) {
			win = true
			break
		}
	}
	return win
}
