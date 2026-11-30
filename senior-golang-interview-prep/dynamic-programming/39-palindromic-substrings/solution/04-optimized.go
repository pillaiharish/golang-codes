package main

func solveOptimized(s string) int {
	count := 0
	expand := func(left, right int) {
		for left >= 0 && right < len(s) && s[left] == s[right] {
			count++
			left--
			right++
		}
	}
	for c := range s {
		expand(c, c)
		expand(c, c+1)
	}
	return count
}
