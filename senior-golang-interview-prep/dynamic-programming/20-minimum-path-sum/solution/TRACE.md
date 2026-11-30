# Q20. 64. Minimum Path Sum — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[][]int{{1,2},{3,4}}
```

Expected result: `7`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(rows=2, cols=2, row=0, col=0)` | — |
| 3 | `call recurse(rows=2, cols=2, row=1, col=0)` | — |
| 4 | `call recurse(rows=2, cols=2, row=1, col=1)` | — |
| 5 | `return recurse` | `4` |
| 6 | `return recurse` | `7` |
| 7 | `call recurse(rows=2, cols=2, row=0, col=1)` | — |
| 8 | `call recurse(rows=2, cols=2, row=1, col=1)` | — |
| 9 | `return recurse` | `4` |
| 10 | `return recurse` | `6` |
| 11 | `return recurse` | `7` |
| 12 | `return solveRecursive` | `7` |

Final result: **`7`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(rows=2, cols=2, row=0, col=0)` | — |
| 3 | `call memoHelper(rows=2, cols=2, row=1, col=0)` | — |
| 4 | `call memoHelper(rows=2, cols=2, row=1, col=1)` | — |
| 5 | `return memoHelper` | `4` |
| 6 | `return memoHelper` | `7` |
| 7 | `call memoHelper(rows=2, cols=2, row=0, col=1)` | — |
| 8 | `call memoHelper(rows=2, cols=2, row=1, col=1)` | — |
| 9 | `return memoHelper` | `4` |
| 10 | `return memoHelper` | `6` |
| 11 | `return memoHelper` | `7` |
| 12 | `return solveMemo` | `7` |

Final result: **`7`**.

## Tabulated

The table counts cost from the start: add this cell to the cheaper valid top/left predecessor.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0][0]` | `1` |
| 3 | `dp[0][1]` | `3` |
| 4 | `dp[1][0]` | `4` |
| 5 | `dp[1][1]` | `7` |

Final result: **`7`**.

## Optimized

Inputs are nonempty rectangular grids. Rolling storage preserves top and left and does not mutate the supplied grid.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `dp[0]` | `1` |
| 3 | `dp[1]` | `3` |
| 4 | `dp[0]` | `4` |
| 5 | `dp[1]` | `7` |

Final result: **`7`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
