package main

func solveMemo(s string) int {
	memo := make(map[[2]int]bool)
	count := 0
	for left := 0; left < len(s); left++ {
		for right := left; right < len(s); right++ {
			if memoHelper(s, left, right, memo) {
				count++
			}
		}
	}
	return count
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
