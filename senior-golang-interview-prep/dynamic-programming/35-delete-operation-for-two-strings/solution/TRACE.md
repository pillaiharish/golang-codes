# Q35. 583. Delete Operation for Two Strings — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
"abc","adc"
```

Expected result: `2`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(firstIndex=0, secondIndex=0)` | — |
| 3 | `call recurse(firstIndex=1, secondIndex=1)` | — |
| 4 | `call recurse(firstIndex=2, secondIndex=1)` | — |
| 5 | `call recurse(firstIndex=3, secondIndex=1)` | — |
| 6 | `return recurse` | `2` |
| 7 | `call recurse(firstIndex=2, secondIndex=2)` | — |
| 8 | `call recurse(firstIndex=3, secondIndex=3)` | — |
| 9 | `return recurse` | `0` |
| 10 | `return recurse` | `0` |
| 11 | `return recurse` | `1` |
| 12 | `call recurse(firstIndex=1, secondIndex=2)` | — |
| 13 | `call recurse(firstIndex=2, secondIndex=2)` | — |
| 14 | `call recurse(firstIndex=3, secondIndex=3)` | — |
| 15 | `return recurse` | `0` |
| 16 | `return recurse` | `0` |
| 17 | `call recurse(firstIndex=1, secondIndex=3)` | — |
| 18 | `return recurse` | `2` |
| 19 | `return recurse` | `1` |
| 20 | `return recurse` | `2` |
| 21 | `return recurse` | `2` |
| 22 | `return solveRecursive` | `2` |

Final result: **`2`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(firstIndex=0, secondIndex=0)` | — |
| 3 | `call memoHelper(firstIndex=1, secondIndex=1)` | — |
| 4 | `call memoHelper(firstIndex=2, secondIndex=1)` | — |
| 5 | `call memoHelper(firstIndex=3, secondIndex=1)` | — |
| 6 | `return memoHelper` | `2` |
| 7 | `call memoHelper(firstIndex=2, secondIndex=2)` | — |
| 8 | `call memoHelper(firstIndex=3, secondIndex=3)` | — |
| 9 | `return memoHelper` | `0` |
| 10 | `return memoHelper` | `0` |
| 11 | `return memoHelper` | `1` |
| 12 | `call memoHelper(firstIndex=1, secondIndex=2)` | — |
| 13 | `call memoHelper(firstIndex=2, secondIndex=2)` | — |
| 14 | `memo hit` | `reuse saved answer` |
| 15 | `return memoHelper` | `0` |
| 16 | `call memoHelper(firstIndex=1, secondIndex=3)` | — |
| 17 | `return memoHelper` | `2` |
| 18 | `return memoHelper` | `1` |
| 19 | `return memoHelper` | `2` |
| 20 | `return memoHelper` | `2` |
| 21 | `return solveMemo` | `2` |

Final result: **`2`**.

## Tabulated

The table uses prefix lengths. Initialize row/column to the cost of deleting that entire prefix.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0][0]` | `0` |
| 3 | `dp[1][0]` | `1` |
| 4 | `dp[2][0]` | `2` |
| 5 | `dp[3][0]` | `3` |
| 6 | `dp[0][0]` | `0` |
| 7 | `dp[0][1]` | `1` |
| 8 | `dp[0][2]` | `2` |
| 9 | `dp[0][3]` | `3` |
| 10 | `dp[1][1]` | `0` |
| 11 | `dp[1][2]` | `1` |
| 12 | `dp[1][3]` | `2` |
| 13 | `dp[2][1]` | `1` |
| 14 | `dp[2][2]` | `2` |
| 15 | `dp[2][3]` | `3` |
| 16 | `dp[3][1]` | `2` |
| 17 | `dp[3][2]` | `3` |
| 18 | `dp[3][3]` | `2` |

Final result: **`2`**.

## Optimized

Unlike Edit Distance, replacement is not available. Turning b into d costs two deletions across the two strings, not one replacement. ASCII indexing matches the stated input.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `dp[0]` | `0` |
| 3 | `dp[1]` | `1` |
| 4 | `dp[2]` | `2` |
| 5 | `dp[3]` | `3` |
| 6 | `diagonal` | `0` |
| 7 | `dp[0]` | `1` |
| 8 | `old` | `1` |
| 9 | `dp[1]` | `0` |
| 10 | `diagonal` | `1` |
| 11 | `old` | `2` |
| 12 | `dp[2]` | `1` |
| 13 | `diagonal` | `2` |
| 14 | `old` | `3` |
| 15 | `dp[3]` | `2` |
| 16 | `diagonal` | `3` |
| 17 | `diagonal` | `1` |
| 18 | `dp[0]` | `2` |
| 19 | `old` | `0` |
| 20 | `dp[1]` | `1` |
| 21 | `diagonal` | `0` |
| 22 | `old` | `1` |
| 23 | `dp[2]` | `2` |
| 24 | `diagonal` | `1` |
| 25 | `old` | `2` |
| 26 | `dp[3]` | `3` |
| 27 | `diagonal` | `2` |
| 28 | `diagonal` | `2` |
| 29 | `dp[0]` | `3` |
| 30 | `old` | `1` |
| 31 | `dp[1]` | `2` |
| 32 | `diagonal` | `1` |
| 33 | `old` | `2` |
| 34 | `dp[2]` | `3` |
| 35 | `diagonal` | `2` |
| 36 | `old` | `3` |
| 37 | `dp[3]` | `2` |
| 38 | `diagonal` | `3` |

Final result: **`2`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
