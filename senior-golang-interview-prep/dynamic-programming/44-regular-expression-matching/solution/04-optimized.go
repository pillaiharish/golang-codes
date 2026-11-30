package main

func solveOptimized(s, p string) bool {
	m, n := len(s), len(p)
	next, current := make([]bool, n+1), make([]bool, n+1)
	for firstIndex := m; firstIndex >= 0; firstIndex-- {
		current[n] = firstIndex == m
		for secondIndex := n - 1; secondIndex >= 0; secondIndex-- {
			matched := firstIndex < m && (p[secondIndex] == '.' || p[secondIndex] == s[firstIndex])
			if secondIndex+1 < n && p[secondIndex+1] == '*' {
				current[secondIndex] = current[secondIndex+2] || (matched && next[secondIndex])
			} else {
				current[secondIndex] = matched && next[secondIndex+1]
			}
		}
		next, current = current, next
	}
	return next[0]
}
