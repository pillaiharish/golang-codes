package main

func solveMemo(s string) int {
	if len(s) == 0 {
		return 0
	}
	pal := palindromes(s)
	memo := make([]int, len(s)+1)
	for position := range memo {
		memo[position] = -1
	}
	return memoHelper(s, pal, 0, memo) - 1
}

func memoHelper(s string, pal [][]bool, index int, memo []int) int {
	if index == len(s) {
		return 0
	}
	if memo[index] != -1 {
		return memo[index]
	}
	best := len(s) - index
	for end := index; end < len(s); end++ {
		if pal[index][end] {
			best = minInt(best, 1+memoHelper(s, pal, end+1, memo))
		}
	}
	memo[index] = best
	return best
}
