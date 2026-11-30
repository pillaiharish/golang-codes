package main

func solveOptimized(nums []int) int {
	previousSmallest, previousLargest := nums[0], nums[0]
	answer := nums[0]
	for _, value := range nums[1:] {
		extendSmallest := value * previousSmallest
		extendLargest := value * previousLargest
		currentSmallest := minInt(value, minInt(extendSmallest, extendLargest))
		currentLargest := maxInt(value, maxInt(extendSmallest, extendLargest))
		answer = maxInt(answer, currentLargest)
		previousSmallest = currentSmallest
		previousLargest = currentLargest
	}
	return answer
}
