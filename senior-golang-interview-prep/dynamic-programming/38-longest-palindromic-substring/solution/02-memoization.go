package main

func solveMemo(s string) string {
	memo := make(map[[2]int]bool)
	bestStart, bestLen := 0, 0
	for left := 0; left < len(s); left++ {
		for right := left; right < len(s); right++ {
			if right-left+1 > bestLen && memoHelper(s, left, right, memo) {
				bestStart, bestLen = left, right-left+1
			}
		}
	}
	return s[bestStart : bestStart+bestLen]
}

func memoHelper(s string, left, right int, memo map[[2]int]bool) bool {
	if left >= right {
		return true
	}
	key := [2]int{left, right}
	if answer, ok := memo[key]; ok {
		return answer
	}
	answer := s[left] == s[right] && memoHelper(s, left+1, right-1, memo)
	memo[key] = answer
	return answer
}
