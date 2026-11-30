package main

func solveMemo(a, b string) int {
	sa, sb := suffixSums(a), suffixSums(b)
	memo := make([][]int, len(a)+1)
	for row := range memo {
		memo[row] = make([]int, len(b)+1)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return memoHelper(a, b, sa, sb, 0, 0, memo)
}

func memoHelper(a, b string, sa, sb []int, firstIndex, secondIndex int, memo [][]int) int {
	if firstIndex == len(a) {
		return sb[secondIndex]
	}
	if secondIndex == len(b) {
		return sa[firstIndex]
	}
	if memo[firstIndex][secondIndex] != -1 {
		return memo[firstIndex][secondIndex]
	}
	answer := 0
	if a[firstIndex] == b[secondIndex] {
		answer = memoHelper(a, b, sa, sb, firstIndex+1, secondIndex+1, memo)
	} else {
		answer = minInt(int(a[firstIndex])+memoHelper(a, b, sa, sb, firstIndex+1, secondIndex, memo), int(b[secondIndex])+memoHelper(a, b, sa, sb, firstIndex, secondIndex+1, memo))
	}
	memo[firstIndex][secondIndex] = answer
	return answer
}
