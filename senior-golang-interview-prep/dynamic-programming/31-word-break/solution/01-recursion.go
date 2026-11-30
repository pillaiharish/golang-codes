package main

func solveRecursive(s string, words []string) bool {
	dict := dictionary(words)
	return recurse(s, dict, 0)
}

func recurse(s string, dict map[string]bool, index int) bool {
	if index == len(s) {
		return true
	}
	answer := false
	for otherIndex := index + 1; otherIndex <= len(s); otherIndex++ {
		if dict[s[index:otherIndex]] && recurse(s, dict, otherIndex) {
			answer = true
			break
		}
	}
	return answer
}
