package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive([]int{1, 2, 3}, []int{2, 4, 5}, []int{20, 50, 30}))
	fmt.Println("Memo:", solveMemo([]int{1, 2, 3}, []int{2, 4, 5}, []int{20, 50, 30}))
	fmt.Println("Tabulated:", solveTabulated([]int{1, 2, 3}, []int{2, 4, 5}, []int{20, 50, 30}))
}
