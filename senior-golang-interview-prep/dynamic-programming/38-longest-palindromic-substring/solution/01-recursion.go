package main

func solveRecursive(s string) string {
	bestStart, bestLen := 0, 0
	for left := 0; left < len(s); left++ {
		for right := left; right < len(s); right++ {
			if right-left+1 > bestLen && recurse(s, left, right) {
				bestStart, bestLen = left, right-left+1
			}
		}
	}
	return s[bestStart : bestStart+bestLen]
}

func recurse(s string, left, right int) bool {
	if left >= right {
		return true
	}
	answer := s[left] == s[right] && recurse(s, left+1, right-1)
	return answer
}
