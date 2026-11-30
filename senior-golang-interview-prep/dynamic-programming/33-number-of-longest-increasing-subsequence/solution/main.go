package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive([]int{1, 3, 2, 4}))
	fmt.Println("Memo:", solveMemo([]int{1, 3, 2, 4}))
	fmt.Println("Tabulated:", solveTabulated([]int{1, 3, 2, 4}))
}
