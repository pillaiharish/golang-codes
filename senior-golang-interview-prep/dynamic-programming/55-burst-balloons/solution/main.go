package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive([]int{2, 3}))
	fmt.Println("Memo:", solveMemo([]int{2, 3}))
	fmt.Println("Tabulated:", solveTabulated([]int{2, 3}))
}
