package main

func solveRecursive(nums []int, target int) int {
	total := 0
	for _, x := range nums {
		total += x
	}
	if target > total || target < -total || (total+target)%2 != 0 {
		return 0
	}
	P := (total + target) / 2

	var ways func(i, rem int) int
	ways = func(i, rem int) int {
		if i == len(nums) {
			if rem == 0 {
				return 1
			}
			return 0
		}
		if rem < 0 {
			return 0
		}

		take := ways(i+1, rem-nums[i])
		skip := ways(i+1, rem)
		return take + skip
	}

	return ways(0, P)
}
