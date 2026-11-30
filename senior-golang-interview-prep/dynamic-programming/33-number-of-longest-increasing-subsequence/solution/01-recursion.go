package main

import "math/big"

func solveRecursive(nums []int) int {
	states := make([]state, len(nums))
	for index := range nums {
		states[index] = recurse(nums, index)
	}
	return totalLongest(states)
}

func recurse(nums []int, index int) state {
	answer := state{1, big.NewInt(1)}
	for otherIndex := 0; otherIndex < index; otherIndex++ {
		if nums[otherIndex] < nums[index] {
			previous := recurse(nums, otherIndex)
			candidateLength := previous.length + 1
			if candidateLength > answer.length {
				answer.length = candidateLength
				answer.count.Set(previous.count)
			} else if candidateLength == answer.length {
				answer.count.Add(answer.count, previous.count)
			}
		}
	}
	return answer
}
