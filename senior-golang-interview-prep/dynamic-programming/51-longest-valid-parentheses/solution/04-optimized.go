package main

func solveOptimized(s string) int {
	best, left, right := 0, 0, 0
	for index := 0; index < len(s); index++ {
		if s[index] == '(' {
			left++
		} else {
			right++
		}
		if left == right {
			best = maxInt(best, left+right)
		} else if right > left {
			left, right = 0, 0
		}
	}
	left, right = 0, 0
	for index := len(s) - 1; index >= 0; index-- {
		if s[index] == '(' {
			left++
		} else {
			right++
		}
		if left == right {
			best = maxInt(best, left+right)
		} else if left > right {
			left, right = 0, 0
		}
	}
	return best
}
