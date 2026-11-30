# Q11. 213. House Robber II — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{4,1,2,7}
```

Expected result: `8`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call robRangeRecursive(index=0, end=3)` | — |
| 3 | `call robRangeRecursive(index=1, end=3)` | — |
| 4 | `call robRangeRecursive(index=2, end=3)` | — |
| 5 | `call robRangeRecursive(index=3, end=3)` | — |
| 6 | `return robRangeRecursive` | `0` |
| 7 | `call robRangeRecursive(index=4, end=3)` | — |
| 8 | `return robRangeRecursive` | `0` |
| 9 | `return robRangeRecursive` | `2` |
| 10 | `call robRangeRecursive(index=3, end=3)` | — |
| 11 | `return robRangeRecursive` | `0` |
| 12 | `return robRangeRecursive` | `2` |
| 13 | `call robRangeRecursive(index=2, end=3)` | — |
| 14 | `call robRangeRecursive(index=3, end=3)` | — |
| 15 | `return robRangeRecursive` | `0` |
| 16 | `call robRangeRecursive(index=4, end=3)` | — |
| 17 | `return robRangeRecursive` | `0` |
| 18 | `return robRangeRecursive` | `2` |
| 19 | `return robRangeRecursive` | `6` |
| 20 | `call robRangeRecursive(index=1, end=4)` | — |
| 21 | `call robRangeRecursive(index=2, end=4)` | — |
| 22 | `call robRangeRecursive(index=3, end=4)` | — |
| 23 | `call robRangeRecursive(index=4, end=4)` | — |
| 24 | `return robRangeRecursive` | `0` |
| 25 | `call robRangeRecursive(index=5, end=4)` | — |
| 26 | `return robRangeRecursive` | `0` |
| 27 | `return robRangeRecursive` | `7` |
| 28 | `call robRangeRecursive(index=4, end=4)` | — |
| 29 | `return robRangeRecursive` | `0` |
| 30 | `return robRangeRecursive` | `7` |
| 31 | `call robRangeRecursive(index=3, end=4)` | — |
| 32 | `call robRangeRecursive(index=4, end=4)` | — |
| 33 | `return robRangeRecursive` | `0` |
| 34 | `call robRangeRecursive(index=5, end=4)` | — |
| 35 | `return robRangeRecursive` | `0` |
| 36 | `return robRangeRecursive` | `7` |
| 37 | `return robRangeRecursive` | `8` |
| 38 | `return solveRecursive` | `8` |

Final result: **`8`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call robRangeMemo(start=0, end=3)` | — |
| 3 | `call robRangeMemoHelper(index=0, end=3)` | — |
| 4 | `call robRangeMemoHelper(index=1, end=3)` | — |
| 5 | `call robRangeMemoHelper(index=2, end=3)` | — |
| 6 | `call robRangeMemoHelper(index=3, end=3)` | — |
| 7 | `return robRangeMemoHelper` | `0` |
| 8 | `call robRangeMemoHelper(index=4, end=3)` | — |
| 9 | `return robRangeMemoHelper` | `0` |
| 10 | `return robRangeMemoHelper` | `2` |
| 11 | `call robRangeMemoHelper(index=3, end=3)` | — |
| 12 | `return robRangeMemoHelper` | `0` |
| 13 | `return robRangeMemoHelper` | `2` |
| 14 | `call robRangeMemoHelper(index=2, end=3)` | — |
| 15 | `memo hit` | `reuse saved answer` |
| 16 | `return robRangeMemoHelper` | `2` |
| 17 | `return robRangeMemoHelper` | `6` |
| 18 | `return robRangeMemo` | `6` |
| 19 | `call robRangeMemo(start=1, end=4)` | — |
| 20 | `call robRangeMemoHelper(index=1, end=4)` | — |
| 21 | `call robRangeMemoHelper(index=2, end=4)` | — |
| 22 | `call robRangeMemoHelper(index=3, end=4)` | — |
| 23 | `call robRangeMemoHelper(index=4, end=4)` | — |
| 24 | `return robRangeMemoHelper` | `0` |
| 25 | `call robRangeMemoHelper(index=5, end=4)` | — |
| 26 | `return robRangeMemoHelper` | `0` |
| 27 | `return robRangeMemoHelper` | `7` |
| 28 | `call robRangeMemoHelper(index=4, end=4)` | — |
| 29 | `return robRangeMemoHelper` | `0` |
| 30 | `return robRangeMemoHelper` | `7` |
| 31 | `call robRangeMemoHelper(index=3, end=4)` | — |
| 32 | `memo hit` | `reuse saved answer` |
| 33 | `return robRangeMemoHelper` | `7` |
| 34 | `return robRangeMemoHelper` | `8` |
| 35 | `return robRangeMemo` | `8` |
| 36 | `return solveMemo` | `8` |

Final result: **`8`**.

## Tabulated

Solve two ranges: exclude the last house, then exclude the first. Take the larger result.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `start` | `robRangeTabulated` |
| 3 | `dp[1]` | `4` |
| 4 | `dp[2]` | `4` |
| 5 | `dp[3]` | `6` |
| 6 | `start` | `robRangeTabulated` |
| 7 | `dp[1]` | `1` |
| 8 | `dp[2]` | `2` |
| 9 | `dp[3]` | `8` |

Final result: **`8`**.

## Optimized

Only the previous two range-prefix answers are needed. The input slice is read without copying or mutation; index/end define each range explicitly.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `n` | `4` |
| 3 | `start` | `robRangeOptimized` |
| 4 | `prev2` | `0` |
| 5 | `prev1` | `0` |
| 6 | `skip` | `0` |
| 7 | `take` | `4` |
| 8 | `current` | `4` |
| 9 | `prev2` | `0` |
| 10 | `prev1` | `4` |
| 11 | `skip` | `4` |
| 12 | `take` | `1` |
| 13 | `current` | `4` |
| 14 | `prev2` | `4` |
| 15 | `prev1` | `4` |
| 16 | `skip` | `4` |
| 17 | `take` | `6` |
| 18 | `current` | `6` |
| 19 | `prev2` | `4` |
| 20 | `prev1` | `6` |
| 21 | `withoutLast` | `6` |
| 22 | `start` | `robRangeOptimized` |
| 23 | `prev2` | `0` |
| 24 | `prev1` | `0` |
| 25 | `skip` | `0` |
| 26 | `take` | `1` |
| 27 | `current` | `1` |
| 28 | `prev2` | `0` |
| 29 | `prev1` | `1` |
| 30 | `skip` | `1` |
| 31 | `take` | `2` |
| 32 | `current` | `2` |
| 33 | `prev2` | `1` |
| 34 | `prev1` | `2` |
| 35 | `skip` | `2` |
| 36 | `take` | `8` |
| 37 | `current` | `8` |
| 38 | `prev2` | `2` |
| 39 | `prev1` | `8` |
| 40 | `withoutFirst` | `8` |

Final result: **`8`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
