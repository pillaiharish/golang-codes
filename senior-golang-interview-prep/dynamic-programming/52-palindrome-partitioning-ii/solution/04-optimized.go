package main

func solveOptimized(s string) int {
	if len(s) == 0 {
		return 0
	}
	cuts := make([]int, len(s)+1)
	for index := range cuts {
		cuts[index] = index - 1
	}
	expand := func(l, r int) {
		for l >= 0 && r < len(s) && s[l] == s[r] {
			cuts[r+1] = minInt(cuts[r+1], cuts[l]+1)
			l--
			r++
		}
	}
	for center := range s {
		expand(center, center)
		expand(center, center+1)
	}
	return cuts[len(s)]
}
