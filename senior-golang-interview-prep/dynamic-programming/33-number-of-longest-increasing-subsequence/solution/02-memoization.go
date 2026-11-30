package main

import "math/big"

func solveMemo(nums []int) int {
	memo := make(map[int]state)
	states := make([]state, len(nums))
	for index := range nums {
		states[index] = memoHelper(nums, index, memo)
	}
	return totalLongest(states)
}

func memoHelper(nums []int, index int, memo map[int]state) state {
	if answer, ok := memo[index]; ok {
		return answer
	}
	answer := state{1, big.NewInt(1)}
	for otherIndex := 0; otherIndex < index; otherIndex++ {
		if nums[otherIndex] < nums[index] {
			previous := memoHelper(nums, otherIndex, memo)
			candidateLength := previous.length + 1
			if candidateLength > answer.length {
				answer.length = candidateLength
				answer.count.Set(previous.count)
			} else if candidateLength == answer.length {
				answer.count.Add(answer.count, previous.count)
			}
		}
	}
	memo[index] = answer
	return answer
}
