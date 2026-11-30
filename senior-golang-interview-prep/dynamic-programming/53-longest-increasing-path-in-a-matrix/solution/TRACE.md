# Q53. 329. Longest Increasing Path in a Matrix — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[][]int{{1,2},{4,3}}
```

Expected result: `4`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(rows=2, cols=2, row=0, col=0)` | — |
| 3 | `call recurse(rows=2, cols=2, row=1, col=0)` | — |
| 4 | `return recurse` | `1` |
| 5 | `call recurse(rows=2, cols=2, row=0, col=1)` | — |
| 6 | `call recurse(rows=2, cols=2, row=1, col=1)` | — |
| 7 | `call recurse(rows=2, cols=2, row=1, col=0)` | — |
| 8 | `return recurse` | `1` |
| 9 | `return recurse` | `2` |
| 10 | `return recurse` | `3` |
| 11 | `return recurse` | `4` |
| 12 | `call recurse(rows=2, cols=2, row=0, col=1)` | — |
| 13 | `call recurse(rows=2, cols=2, row=1, col=1)` | — |
| 14 | `call recurse(rows=2, cols=2, row=1, col=0)` | — |
| 15 | `return recurse` | `1` |
| 16 | `return recurse` | `2` |
| 17 | `return recurse` | `3` |
| 18 | `call recurse(rows=2, cols=2, row=1, col=0)` | — |
| 19 | `return recurse` | `1` |
| 20 | `call recurse(rows=2, cols=2, row=1, col=1)` | — |
| 21 | `call recurse(rows=2, cols=2, row=1, col=0)` | — |
| 22 | `return recurse` | `1` |
| 23 | `return recurse` | `2` |
| 24 | `return solveRecursive` | `4` |

Final result: **`4`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(rows=2, cols=2, row=0, col=0)` | — |
| 3 | `call memoHelper(rows=2, cols=2, row=1, col=0)` | — |
| 4 | `return memoHelper` | `1` |
| 5 | `call memoHelper(rows=2, cols=2, row=0, col=1)` | — |
| 6 | `call memoHelper(rows=2, cols=2, row=1, col=1)` | — |
| 7 | `call memoHelper(rows=2, cols=2, row=1, col=0)` | — |
| 8 | `memo hit` | `reuse saved answer` |
| 9 | `return memoHelper` | `1` |
| 10 | `return memoHelper` | `2` |
| 11 | `return memoHelper` | `3` |
| 12 | `return memoHelper` | `4` |
| 13 | `call memoHelper(rows=2, cols=2, row=0, col=1)` | — |
| 14 | `memo hit` | `reuse saved answer` |
| 15 | `return memoHelper` | `3` |
| 16 | `call memoHelper(rows=2, cols=2, row=1, col=0)` | — |
| 17 | `memo hit` | `reuse saved answer` |
| 18 | `return memoHelper` | `1` |
| 19 | `call memoHelper(rows=2, cols=2, row=1, col=1)` | — |
| 20 | `memo hit` | `reuse saved answer` |
| 21 | `return memoHelper` | `2` |
| 22 | `return solveMemo` | `4` |

Final result: **`4`**.

## Tabulated

Sort cells from larger to smaller before filling the table. Strict increase prevents cycles.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[1][0]` | `1` |
| 3 | `dp[1][1]` | `1` |
| 4 | `dp[1][1]` | `2` |
| 5 | `dp[0][1]` | `1` |
| 6 | `dp[0][1]` | `3` |
| 7 | `dp[0][0]` | `1` |
| 8 | `dp[0][0]` | `2` |
| 9 | `dp[0][0]` | `4` |

Final result: **`4`**.

## Optimized

V=m*n. Topological layers remove sorting and recursion but do not reduce asymptotic memory below O(V). A cached path length can be reused by many starting cells; a global visited flag that merely skips repeated cells would lose answers.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `rows` | `2` |
| 3 | `cols` | `2` |
| 4 | `nr` | `1` |
| 5 | `nc` | `0` |
| 6 | `nr` | `-1` |
| 7 | `nc` | `0` |
| 8 | `nr` | `0` |
| 9 | `nc` | `1` |
| 10 | `nr` | `0` |
| 11 | `nc` | `-1` |
| 12 | `nr` | `1` |
| 13 | `nc` | `1` |
| 14 | `nr` | `-1` |
| 15 | `nc` | `1` |
| 16 | `nr` | `0` |
| 17 | `nc` | `2` |
| 18 | `nr` | `0` |
| 19 | `nc` | `0` |
| 20 | `nr` | `2` |
| 21 | `nc` | `0` |
| 22 | `nr` | `0` |
| 23 | `nc` | `0` |
| 24 | `nr` | `1` |
| 25 | `nc` | `1` |
| 26 | `nr` | `1` |
| 27 | `nc` | `-1` |
| 28 | `queue` | `[{1 0}]` |
| 29 | `nr` | `2` |
| 30 | `nc` | `1` |
| 31 | `nr` | `0` |
| 32 | `nc` | `1` |
| 33 | `nr` | `1` |
| 34 | `nc` | `2` |
| 35 | `nr` | `1` |
| 36 | `nc` | `0` |
| 37 | `head` | `0` |
| 38 | `layers` | `0` |
| 39 | `end` | `1` |
| 40 | `value` | `{1 0}` |
| 41 | `nr` | `2` |
| 42 | `nc` | `0` |
| 43 | `nr` | `0` |
| 44 | `nc` | `0` |
| 45 | `nr` | `1` |
| 46 | `nc` | `1` |
| 47 | `queue` | `[{1 0} {1 1}]` |
| 48 | `nr` | `1` |
| 49 | `nc` | `-1` |
| 50 | `end` | `2` |
| 51 | `value` | `{1 1}` |
| 52 | `nr` | `2` |
| 53 | `nc` | `1` |
| 54 | `nr` | `0` |
| 55 | `nc` | `1` |
| 56 | `queue` | `[{1 0} {1 1} {0 1}]` |
| 57 | `nr` | `1` |
| 58 | `nc` | `2` |
| 59 | `nr` | `1` |
| 60 | `nc` | `0` |
| 61 | `end` | `3` |
| 62 | `value` | `{0 1}` |
| 63 | `nr` | `1` |
| 64 | `nc` | `1` |
| 65 | `nr` | `-1` |
| 66 | `nc` | `1` |
| 67 | `nr` | `0` |
| 68 | `nc` | `2` |
| 69 | `nr` | `0` |
| 70 | `nc` | `0` |
| 71 | `queue` | `[{1 0} {1 1} {0 1} {0 0}]` |
| 72 | `end` | `4` |
| 73 | `value` | `{0 0}` |
| 74 | `nr` | `1` |
| 75 | `nc` | `0` |
| 76 | `nr` | `-1` |
| 77 | `nc` | `0` |
| 78 | `nr` | `0` |
| 79 | `nc` | `1` |
| 80 | `nr` | `0` |

Showing the first 80 records; 1 later records are omitted to keep this trace readable. Continue the same steps to reach the final result below.

Final result: **`4`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
