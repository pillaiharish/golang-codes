package main

func solveMemo(n int) bool {
	memo := make(map[int]bool)
	return memoHelper(n, memo)
}

func memoHelper(k int, memo map[int]bool) bool {
	if k <= 1 {
		return false
	}
	if answer, ok := memo[k]; ok {
		return answer
	}
	win := false
	for value := 1; value < k; value++ {
		if k%value == 0 && !memoHelper(k-value, memo) {
			win = true
			break
		}
	}
	memo[k] = win
	return win
}
