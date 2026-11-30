package main

type item struct{ zeros, ones int }

func costs(strs []string) []item {
	out := make([]item, len(strs))
	for index, s := range strs {
		for otherIndex := range s {
			if s[otherIndex] == '0' {
				out[index].zeros++
			} else {
				out[index].ones++
			}
		}
	}
	return out
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
