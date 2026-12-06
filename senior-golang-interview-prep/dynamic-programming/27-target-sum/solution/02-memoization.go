package main

func solveMemo(nums []int, target int) int {
	total := 0
	for _, x := range nums {
		total += x
	}
	if target > total || target < -total || (total+target)%2 != 0 {
		return 0
	}
	P := (total + target) / 2

	memo := make(map[[2]int]int)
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

		key := [2]int{i, rem}
		if answer, found := memo[key]; found {
			return answer
		}

		take := ways(i+1, rem-nums[i])
		skip := ways(i+1, rem)
		memo[key] = take + skip
		return memo[key]
	}

	return ways(0, P)
}
