package main

func dictionary(words []string) map[string]bool {
	d := make(map[string]bool)
	for _, w := range words {
		d[w] = true
	}
	return d
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
