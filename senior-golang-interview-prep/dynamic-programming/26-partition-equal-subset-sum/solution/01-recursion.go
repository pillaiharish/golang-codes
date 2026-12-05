package main

func solveRecursive(nums []int) bool {
	total := 0
	for _, x := range nums {
		total += x
	}
	if total%2 != 0 {
		return false
	}

	var canMake func(i, rem int) bool
	canMake = func(i, rem int) bool {
		if rem == 0 {
			return true
		}
		if rem < 0 || i == len(nums) {
			return false
		}
		return canMake(i+1, rem-nums[i]) || canMake(i+1, rem)
	}

	return canMake(0, total/2)
}
