package main

func solveRecursive(s string) int {

	return decodeRecursive(s, 0)
}
func decodeRecursive(s string, index int) int {
	if index == len(s) {
		return 1
	}
	if s[index] == '0' {
		return 0
	}

	oneDigit := decodeRecursive(s, index+1)
	twoDigits := 0
	if index+1 < len(s) {
		value := int(s[index]-'0')*10 + int(s[index+1]-'0')
		if value >= 10 && value <= 26 {
			twoDigits = decodeRecursive(s, index+2)
		}
	}
	ways := oneDigit + twoDigits

	return ways
}
