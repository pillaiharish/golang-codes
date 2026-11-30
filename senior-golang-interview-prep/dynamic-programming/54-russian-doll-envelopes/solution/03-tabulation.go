package main

func solveTabulated(envelopes [][]int) int {
	items := ordered(envelopes)
	dp := make([]int, len(items))
	best := 0
	for index := range items {
		dp[index] = 1
		for otherIndex := 0; otherIndex < index; otherIndex++ {
			if items[otherIndex][0] < items[index][0] && items[otherIndex][1] < items[index][1] {
				dp[index] = maxInt(dp[index], dp[otherIndex]+1)
			}
		}
		best = maxInt(best, dp[index])
	}
	return best
}
