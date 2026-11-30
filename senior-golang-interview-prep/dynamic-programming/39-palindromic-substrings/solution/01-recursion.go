package main

func solveRecursive(s string) int {
	count := 0
	for left := 0; left < len(s); left++ {
		for right := left; right < len(s); right++ {
			if recurse(s, left, right) {
				count++
			}
		}
	}
	return count
}

func recurse(s string, left, right int) bool {
	if left >= right {
		return true
	}
	answer := s[left] == s[right] && recurse(s, left+1, right-1)
	return answer
}
