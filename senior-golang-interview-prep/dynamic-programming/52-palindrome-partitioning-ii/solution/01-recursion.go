package main

func solveRecursive(s string) int {
	if len(s) == 0 {
		return 0
	}
	pal := palindromes(s)
	return recurse(s, pal, 0) - 1
}

func recurse(s string, pal [][]bool, index int) int {
	if index == len(s) {
		return 0
	}
	best := len(s) - index
	for end := index; end < len(s); end++ {
		if pal[index][end] {
			best = minInt(best, 1+recurse(s, pal, end+1))
		}
	}
	return best
}
