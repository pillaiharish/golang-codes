package main

func solveTabulated(nums []int) int {
	smallest := make([]int, len(nums))
	largest := make([]int, len(nums))
	smallest[0], largest[0] = nums[0], nums[0]
	answer := nums[0]
	for index := 1; index < len(nums); index++ {
		value := nums[index]
		extendSmallest := value * smallest[index-1]
		extendLargest := value * largest[index-1]
		smallest[index] = minInt(value, minInt(extendSmallest, extendLargest))
		largest[index] = maxInt(value, maxInt(extendSmallest, extendLargest))
		answer = maxInt(answer, largest[index])
	}
	return answer
}
