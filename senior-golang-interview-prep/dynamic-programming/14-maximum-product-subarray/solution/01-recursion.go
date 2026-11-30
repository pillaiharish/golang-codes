package main

func solveRecursive(nums []int) int {

	answer := nums[0]
	for index := range nums {
		_, largest := productsRecursive(nums, index)
		answer = maxInt(answer, largest)
	}
	return answer
}
func productsRecursive(nums []int, index int) (int, int) {
	if index == 0 {
		return nums[0], nums[0]
	}

	previousSmallest, previousLargest := productsRecursive(nums, index-1)
	value := nums[index]
	extendSmallest := value * previousSmallest
	extendLargest := value * previousLargest
	smallest := minInt(value, minInt(extendSmallest, extendLargest))
	largest := maxInt(value, maxInt(extendSmallest, extendLargest))

	return smallest, largest
}
