package main

func solveRecursive(s string) int {
	best := 0
	for index := range s {
		best = maxInt(best, recurse(s, index))
	}
	return best
}

func recurse(s string, index int) int {
	if index < 0 || s[index] == '(' {
		return 0
	}
	previous := recurse(s, index-1)
	opening := index - previous - 1
	answer := 0
	if opening >= 0 && s[opening] == '(' {
		answer = previous + 2 + recurse(s, opening-1)
	}
	return answer
}
