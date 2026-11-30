package main

import (
	"fmt"
	"reflect"
	"testing"
)

func TestVariants(t *testing.T) {
	cases := []struct {
		grid [][]int
		want int
	}{
		{[][]int{{0, 1}, {0, 0}}, 1},
		{[][]int{{0, 0, 0}, {0, 1, 0}, {0, 0, 0}}, 2},
		{[][]int{{1}}, 0},
		{[][]int{{0}}, 1},
		{[][]int{{0, 1, 0}}, 0},
		{[][]int{{0, 0}, {0, 1}}, 0},
	}
	variants := map[string]func([][]int) int{
		"Recursive": solveRecursive,
		"Memo":      solveMemo,
		"Tabulated": solveTabulated,
		"Optimized": solveOptimized,
	}
	for name, solve := range variants {
		for i, tc := range cases {
			t.Run(fmt.Sprintf("%s/case_%d", name, i), func(t *testing.T) {
				before := fmt.Sprintf("%#v", tc)
				got := solve(tc.grid)
				if !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("got %v, want %v", got, tc.want)
				}
				if after := fmt.Sprintf("%#v", tc); after != before {
					t.Fatal("solution mutated its input")
				}
			})
		}
	}
}

func TestLargeDeadEnd(t *testing.T) {
	g := make([][]int, 40)
	for r := range g {
		g[r] = make([]int, 40)
	}
	for c := range g[39] {
		g[39][c] = 1
	}
	for _, fn := range []func([][]int) int{solveMemo, solveTabulated, solveOptimized} {
		if got := fn(g); got != 0 {
			t.Fatalf("dead end: %d", got)
		}
	}
}
