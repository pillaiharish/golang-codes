package main

func total(stones []int) int {
	s := 0
	for _, value := range stones {
		s += value
	}
	return s
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
