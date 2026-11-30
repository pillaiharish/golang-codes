# Q23. 174. Dungeon Game — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[][]int{{-3,5},{-1,-2}}
```

Expected result: `4`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(rows=2, cols=2, row=0, col=0)` | — |
| 3 | `call recurse(rows=2, cols=2, row=1, col=0)` | — |
| 4 | `call recurse(rows=2, cols=2, row=1, col=1)` | — |
| 5 | `return recurse` | `3` |
| 6 | `return recurse` | `4` |
| 7 | `call recurse(rows=2, cols=2, row=0, col=1)` | — |
| 8 | `call recurse(rows=2, cols=2, row=1, col=1)` | — |
| 9 | `return recurse` | `3` |
| 10 | `return recurse` | `1` |
| 11 | `return recurse` | `4` |
| 12 | `return solveRecursive` | `4` |

Final result: **`4`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(rows=2, cols=2, row=0, col=0)` | — |
| 3 | `call memoHelper(rows=2, cols=2, row=1, col=0)` | — |
| 4 | `call memoHelper(rows=2, cols=2, row=1, col=1)` | — |
| 5 | `return memoHelper` | `3` |
| 6 | `return memoHelper` | `4` |
| 7 | `call memoHelper(rows=2, cols=2, row=0, col=1)` | — |
| 8 | `call memoHelper(rows=2, cols=2, row=1, col=1)` | — |
| 9 | `return memoHelper` | `3` |
| 10 | `return memoHelper` | `1` |
| 11 | `return memoHelper` | `4` |
| 12 | `return solveMemo` | `4` |

Final result: **`4`**.

## Tabulated

Fill backward from the exit. You need at least one health after every move.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0][0]` | `9223372036854775807` |
| 3 | `dp[0][1]` | `9223372036854775807` |
| 4 | `dp[0][2]` | `9223372036854775807` |
| 5 | `dp[1][0]` | `9223372036854775807` |
| 6 | `dp[1][1]` | `9223372036854775807` |
| 7 | `dp[1][2]` | `9223372036854775807` |
| 8 | `dp[2][0]` | `9223372036854775807` |
| 9 | `dp[2][1]` | `9223372036854775807` |
| 10 | `dp[2][2]` | `9223372036854775807` |
| 11 | `dp[2][1]` | `1` |
| 12 | `dp[1][2]` | `1` |
| 13 | `dp[1][1]` | `3` |
| 14 | `dp[1][0]` | `4` |
| 15 | `dp[0][1]` | `1` |
| 16 | `dp[0][0]` | `4` |

Final result: **`4`**.

## Optimized

The padded unreachable borders are never used in subtraction: every real cell has a finite next requirement, seeded at the exit. Reverse traversal keeps the required below/right values alive.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `cols` | `2` |
| 3 | `dp[0]` | `9223372036854775807` |
| 4 | `dp[1]` | `9223372036854775807` |
| 5 | `dp[2]` | `9223372036854775807` |
| 6 | `dp[1]` | `1` |
| 7 | `dp[1]` | `3` |
| 8 | `dp[0]` | `4` |
| 9 | `dp[1]` | `1` |
| 10 | `dp[0]` | `4` |

Final result: **`4`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
