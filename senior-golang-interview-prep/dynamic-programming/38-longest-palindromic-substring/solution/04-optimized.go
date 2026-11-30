package main

func solveOptimized(s string) string {
	start, size := 0, 0
	expand := func(left, right int) {
		for left >= 0 && right < len(s) && s[left] == s[right] {
			if right-left+1 > size {
				start, size = left, right-left+1
			}
			left--
			right++
		}
	}
	for c := range s {
		expand(c, c)
		expand(c, c+1)
	}
	return s[start : start+size]
}
