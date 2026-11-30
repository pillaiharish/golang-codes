package main

func solveOptimized(s, t string) bool {
	index := 0
	for otherIndex := 0; otherIndex < len(t) && index < len(s); otherIndex++ {
		if s[index] == t[otherIndex] {
			index++
		}
	}
	return index == len(s)
}
