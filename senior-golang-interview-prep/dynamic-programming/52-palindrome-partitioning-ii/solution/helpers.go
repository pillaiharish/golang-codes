package main

func palindromes(s string) [][]bool {
	n := len(s)
	pal := make([][]bool, n)
	for index := range pal {
		pal[index] = make([]bool, n)
	}
	for l := n - 1; l >= 0; l-- {
		for r := l; r < n; r++ {
			pal[l][r] = s[l] == s[r] && (r-l < 2 || pal[l+1][r-1])
		}
	}
	return pal
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
