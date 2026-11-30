# Q18. 62. Unique Paths — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
2,4
```

Expected result: `4`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive(rows=2, cols=4)` | — |
| 2 | `call recurse(rows=2, cols=4, row=0, col=0)` | — |
| 3 | `call recurse(rows=2, cols=4, row=1, col=0)` | — |
| 4 | `call recurse(rows=2, cols=4, row=2, col=0)` | — |
| 5 | `return recurse` | `0` |
| 6 | `call recurse(rows=2, cols=4, row=1, col=1)` | — |
| 7 | `call recurse(rows=2, cols=4, row=2, col=1)` | — |
| 8 | `return recurse` | `0` |
| 9 | `call recurse(rows=2, cols=4, row=1, col=2)` | — |
| 10 | `call recurse(rows=2, cols=4, row=2, col=2)` | — |
| 11 | `return recurse` | `0` |
| 12 | `call recurse(rows=2, cols=4, row=1, col=3)` | — |
| 13 | `return recurse` | `1` |
| 14 | `return recurse` | `1` |
| 15 | `return recurse` | `1` |
| 16 | `return recurse` | `1` |
| 17 | `call recurse(rows=2, cols=4, row=0, col=1)` | — |
| 18 | `call recurse(rows=2, cols=4, row=1, col=1)` | — |
| 19 | `call recurse(rows=2, cols=4, row=2, col=1)` | — |
| 20 | `return recurse` | `0` |
| 21 | `call recurse(rows=2, cols=4, row=1, col=2)` | — |
| 22 | `call recurse(rows=2, cols=4, row=2, col=2)` | — |
| 23 | `return recurse` | `0` |
| 24 | `call recurse(rows=2, cols=4, row=1, col=3)` | — |
| 25 | `return recurse` | `1` |
| 26 | `return recurse` | `1` |
| 27 | `return recurse` | `1` |
| 28 | `call recurse(rows=2, cols=4, row=0, col=2)` | — |
| 29 | `call recurse(rows=2, cols=4, row=1, col=2)` | — |
| 30 | `call recurse(rows=2, cols=4, row=2, col=2)` | — |
| 31 | `return recurse` | `0` |
| 32 | `call recurse(rows=2, cols=4, row=1, col=3)` | — |
| 33 | `return recurse` | `1` |
| 34 | `return recurse` | `1` |
| 35 | `call recurse(rows=2, cols=4, row=0, col=3)` | — |
| 36 | `call recurse(rows=2, cols=4, row=1, col=3)` | — |
| 37 | `return recurse` | `1` |
| 38 | `call recurse(rows=2, cols=4, row=0, col=4)` | — |
| 39 | `return recurse` | `0` |
| 40 | `return recurse` | `1` |
| 41 | `return recurse` | `2` |
| 42 | `return recurse` | `3` |
| 43 | `return recurse` | `4` |
| 44 | `return solveRecursive` | `4` |

Final result: **`4`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo(rows=2, cols=4)` | — |
| 2 | `call memoHelper(rows=2, cols=4, row=0, col=0)` | — |
| 3 | `call memoHelper(rows=2, cols=4, row=1, col=0)` | — |
| 4 | `call memoHelper(rows=2, cols=4, row=2, col=0)` | — |
| 5 | `return memoHelper` | `0` |
| 6 | `call memoHelper(rows=2, cols=4, row=1, col=1)` | — |
| 7 | `call memoHelper(rows=2, cols=4, row=2, col=1)` | — |
| 8 | `return memoHelper` | `0` |
| 9 | `call memoHelper(rows=2, cols=4, row=1, col=2)` | — |
| 10 | `call memoHelper(rows=2, cols=4, row=2, col=2)` | — |
| 11 | `return memoHelper` | `0` |
| 12 | `call memoHelper(rows=2, cols=4, row=1, col=3)` | — |
| 13 | `return memoHelper` | `1` |
| 14 | `return memoHelper` | `1` |
| 15 | `return memoHelper` | `1` |
| 16 | `return memoHelper` | `1` |
| 17 | `call memoHelper(rows=2, cols=4, row=0, col=1)` | — |
| 18 | `call memoHelper(rows=2, cols=4, row=1, col=1)` | — |
| 19 | `memo hit` | `reuse saved answer` |
| 20 | `return memoHelper` | `1` |
| 21 | `call memoHelper(rows=2, cols=4, row=0, col=2)` | — |
| 22 | `call memoHelper(rows=2, cols=4, row=1, col=2)` | — |
| 23 | `memo hit` | `reuse saved answer` |
| 24 | `return memoHelper` | `1` |
| 25 | `call memoHelper(rows=2, cols=4, row=0, col=3)` | — |
| 26 | `call memoHelper(rows=2, cols=4, row=1, col=3)` | — |
| 27 | `return memoHelper` | `1` |
| 28 | `call memoHelper(rows=2, cols=4, row=0, col=4)` | — |
| 29 | `return memoHelper` | `0` |
| 30 | `return memoHelper` | `1` |
| 31 | `return memoHelper` | `2` |
| 32 | `return memoHelper` | `3` |
| 33 | `return memoHelper` | `4` |
| 34 | `return solveMemo` | `4` |

Final result: **`4`**.

## Tabulated

The table counts paths into each cell instead: add above and left. Boundary cells have one path.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0][0]` | `1` |
| 3 | `dp[0][1]` | `1` |
| 4 | `dp[0][2]` | `1` |
| 5 | `dp[0][3]` | `1` |
| 6 | `dp[1][0]` | `1` |
| 7 | `dp[1][1]` | `2` |
| 8 | `dp[1][2]` | `3` |
| 9 | `dp[1][3]` | `4` |

Final result: **`4`**.

## Optimized

In a left-to-right rolling row, dp[c] is still above while dp[c-1] is already the current left neighbor. Positive dimensions and the official answer bounds are assumed.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `dp[0]` | `1` |
| 3 | `dp[1]` | `1` |
| 4 | `dp[2]` | `1` |
| 5 | `dp[3]` | `1` |
| 6 | `dp[1]` | `2` |
| 7 | `dp[2]` | `3` |
| 8 | `dp[3]` | `4` |

Final result: **`4`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
