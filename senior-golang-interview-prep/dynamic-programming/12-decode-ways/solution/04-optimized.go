package main

func solveOptimized(s string) int {
	prev2, prev1 := 0, 1
	for length := 1; length <= len(s); length++ {
		current := 0
		if s[length-1] != '0' {
			current += prev1
		}
		if length >= 2 {
			value := int(s[length-2]-'0')*10 + int(s[length-1]-'0')
			if value >= 10 && value <= 26 {
				current += prev2
			}
		}
		prev2 = prev1
		prev1 = current
	}
	return prev1
}
