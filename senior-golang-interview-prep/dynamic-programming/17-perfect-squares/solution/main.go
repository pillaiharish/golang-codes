package main

import "fmt"

func main() {
	fmt.Println("Recursive:", solveRecursive(0))
	fmt.Println("Memo:", solveMemo(0))
	fmt.Println("Tabulated:", solveTabulated(0))
}
