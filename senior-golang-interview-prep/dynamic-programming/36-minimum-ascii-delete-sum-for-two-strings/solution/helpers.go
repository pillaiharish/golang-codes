package main

func suffixSums(s string) []int {
	out := make([]int, len(s)+1)
	for firstIndex := len(s) - 1; firstIndex >= 0; firstIndex-- {
		out[firstIndex] = out[firstIndex+1] + int(s[firstIndex])
	}
	return out
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
