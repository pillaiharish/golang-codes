package main

func solveMemo(nums []int) bool {
	total := 0
	for _, x := range nums {
		total += x
	}
	if total%2 != 0 {
		return false
	}

	memo := make(map[[2]int]bool)
	var canMake func(i, rem int) bool
	canMake = func(i, rem int) bool {
		if rem == 0 {
			return true
		}
		if rem < 0 || i == len(nums) {
			return false
		}

		key := [2]int{i, rem}
		if answer, found := memo[key]; found {
			return answer
		}

		memo[key] = canMake(i+1, rem-nums[i]) || canMake(i+1, rem)
		return memo[key]
	}

	return canMake(0, total/2)
}
