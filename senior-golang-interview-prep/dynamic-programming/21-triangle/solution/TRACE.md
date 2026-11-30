# Q21. 120. Triangle — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[][]int{{1},{2,3},{4,5,6}}
```

Expected result: `7`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(row=0, col=0)` | — |
| 3 | `call recurse(row=1, col=0)` | — |
| 4 | `call recurse(row=2, col=0)` | — |
| 5 | `return recurse` | `4` |
| 6 | `call recurse(row=2, col=1)` | — |
| 7 | `return recurse` | `5` |
| 8 | `return recurse` | `6` |
| 9 | `call recurse(row=1, col=1)` | — |
| 10 | `call recurse(row=2, col=1)` | — |
| 11 | `return recurse` | `5` |
| 12 | `call recurse(row=2, col=2)` | — |
| 13 | `return recurse` | `6` |
| 14 | `return recurse` | `8` |
| 15 | `return recurse` | `7` |
| 16 | `return solveRecursive` | `7` |

Final result: **`7`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(row=0, col=0)` | — |
| 3 | `call memoHelper(row=1, col=0)` | — |
| 4 | `call memoHelper(row=2, col=0)` | — |
| 5 | `return memoHelper` | `4` |
| 6 | `call memoHelper(row=2, col=1)` | — |
| 7 | `return memoHelper` | `5` |
| 8 | `return memoHelper` | `6` |
| 9 | `call memoHelper(row=1, col=1)` | — |
| 10 | `call memoHelper(row=2, col=1)` | — |
| 11 | `return memoHelper` | `5` |
| 12 | `call memoHelper(row=2, col=2)` | — |
| 13 | `return memoHelper` | `6` |
| 14 | `return memoHelper` | `8` |
| 15 | `return memoHelper` | `7` |
| 16 | `return solveMemo` | `7` |

Final result: **`7`**.

## Tabulated

Copy the last row, then work upward so both children are ready.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[2]` | `[4 5 6]` |
| 3 | `dp[1]` | `[2 3]` |
| 4 | `dp[1][0]` | `6` |
| 5 | `dp[1][1]` | `8` |
| 6 | `dp[0]` | `[1]` |
| 7 | `dp[0][0]` | `7` |

Final result: **`7`**.

## Optimized

Copy the last row before updating; assigning the slice directly would mutate the caller’s triangle. Negative values are valid and memoization uses presence rather than a numeric sentinel.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `dp` | `[4 5 6]` |
| 3 | `dp[0]` | `6` |
| 4 | `dp[1]` | `8` |
| 5 | `dp[0]` | `7` |

Final result: **`7`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
