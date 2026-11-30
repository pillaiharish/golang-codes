package main

func solveMemo(nums []int) int {
	smallestMemo := make([]int, len(nums))
	largestMemo := make([]int, len(nums))
	computed := make([]bool, len(nums))
	answer := nums[0]
	for index := range nums {
		_, largest := productsMemo(nums, index, smallestMemo, largestMemo, computed)
		answer = maxInt(answer, largest)
	}
	return answer
}
func productsMemo(nums []int, index int, smallestMemo, largestMemo []int, computed []bool) (int, int) {
	if index == 0 {
		return nums[0], nums[0]
	}
	if computed[index] {
		return smallestMemo[index], largestMemo[index]
	}
	previousSmallest, previousLargest := productsMemo(nums, index-1, smallestMemo, largestMemo, computed)
	value := nums[index]
	extendSmallest := value * previousSmallest
	extendLargest := value * previousLargest
	smallest := minInt(value, minInt(extendSmallest, extendLargest))
	largest := maxInt(value, maxInt(extendSmallest, extendLargest))
	smallestMemo[index], largestMemo[index] = smallest, largest
	computed[index] = true
	return smallest, largest
}
