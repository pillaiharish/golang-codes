package main

func solveMemo(s string) int {
	memo := make([]int, len(s))
	for index := range memo {
		memo[index] = -1
	}
	return decodeMemo(s, 0, memo)
}
func decodeMemo(s string, index int, memo []int) int {
	if index == len(s) {
		return 1
	}
	if s[index] == '0' {
		return 0
	}
	if memo[index] != -1 {
		return memo[index]
	}
	oneDigit := decodeMemo(s, index+1, memo)
	twoDigits := 0
	if index+1 < len(s) {
		value := int(s[index]-'0')*10 + int(s[index+1]-'0')
		if value >= 10 && value <= 26 {
			twoDigits = decodeMemo(s, index+2, memo)
		}
	}
	ways := oneDigit + twoDigits
	memo[index] = ways
	return ways
}
