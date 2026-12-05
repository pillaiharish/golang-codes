package main

import "fmt"

func main() {
	for _, tc := range []struct {
		nums   []int
		target int
	}{
		{[]int{1, 1, 1, 1, 1}, 3},
		{[]int{1, 0}, 1},
		{[]int{0, 0}, 0},
		{[]int{1}, -1},
	} {
		fmt.Printf("nums=%v, target=%d\n", tc.nums, tc.target)
		fmt.Println("Recursive:", solveRecursive(tc.nums, tc.target))
		fmt.Println("Memo:", solveMemo(tc.nums, tc.target))
		fmt.Println("Tabulated:", solveTabulated(tc.nums, tc.target))
		fmt.Println("Optimized:", solveOptimized(tc.nums, tc.target))
	}
}
