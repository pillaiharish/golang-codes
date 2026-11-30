package main

func solveOptimized(s, p string) bool {
	m, n := len(s), len(p)
	next, current := make([]bool, n+1), make([]bool, n+1)
	for firstIndex := m; firstIndex >= 0; firstIndex-- {
		current[n] = firstIndex == m
		for secondIndex := n - 1; secondIndex >= 0; secondIndex-- {
			if p[secondIndex] == '*' {
				current[secondIndex] = current[secondIndex+1] || (firstIndex < m && next[secondIndex])
			} else {
				current[secondIndex] = firstIndex < m && (p[secondIndex] == '?' || p[secondIndex] == s[firstIndex]) && next[secondIndex+1]
			}
		}
		next, current = current, next
	}
	return next[0]
}
