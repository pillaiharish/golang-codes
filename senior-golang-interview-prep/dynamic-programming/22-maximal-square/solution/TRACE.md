# Q22. 221. Maximal Square — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]string{"11","11"}
```

Expected result: `4`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(rows=2, cols=2, row=0, col=0)` | — |
| 3 | `call recurse(rows=2, cols=2, row=1, col=0)` | — |
| 4 | `call recurse(rows=2, cols=2, row=2, col=0)` | — |
| 5 | `return recurse` | `0` |
| 6 | `call recurse(rows=2, cols=2, row=1, col=1)` | — |
| 7 | `call recurse(rows=2, cols=2, row=2, col=1)` | — |
| 8 | `return recurse` | `0` |
| 9 | `call recurse(rows=2, cols=2, row=1, col=2)` | — |
| 10 | `return recurse` | `0` |
| 11 | `call recurse(rows=2, cols=2, row=2, col=2)` | — |
| 12 | `return recurse` | `0` |
| 13 | `return recurse` | `1` |
| 14 | `call recurse(rows=2, cols=2, row=2, col=1)` | — |
| 15 | `return recurse` | `0` |
| 16 | `return recurse` | `1` |
| 17 | `call recurse(rows=2, cols=2, row=0, col=1)` | — |
| 18 | `call recurse(rows=2, cols=2, row=1, col=1)` | — |
| 19 | `call recurse(rows=2, cols=2, row=2, col=1)` | — |
| 20 | `return recurse` | `0` |
| 21 | `call recurse(rows=2, cols=2, row=1, col=2)` | — |
| 22 | `return recurse` | `0` |
| 23 | `call recurse(rows=2, cols=2, row=2, col=2)` | — |
| 24 | `return recurse` | `0` |
| 25 | `return recurse` | `1` |
| 26 | `call recurse(rows=2, cols=2, row=0, col=2)` | — |
| 27 | `return recurse` | `0` |
| 28 | `call recurse(rows=2, cols=2, row=1, col=2)` | — |
| 29 | `return recurse` | `0` |
| 30 | `return recurse` | `1` |
| 31 | `call recurse(rows=2, cols=2, row=1, col=1)` | — |
| 32 | `call recurse(rows=2, cols=2, row=2, col=1)` | — |
| 33 | `return recurse` | `0` |
| 34 | `call recurse(rows=2, cols=2, row=1, col=2)` | — |
| 35 | `return recurse` | `0` |
| 36 | `call recurse(rows=2, cols=2, row=2, col=2)` | — |
| 37 | `return recurse` | `0` |
| 38 | `return recurse` | `1` |
| 39 | `return recurse` | `2` |
| 40 | `call recurse(rows=2, cols=2, row=0, col=1)` | — |
| 41 | `call recurse(rows=2, cols=2, row=1, col=1)` | — |
| 42 | `call recurse(rows=2, cols=2, row=2, col=1)` | — |
| 43 | `return recurse` | `0` |
| 44 | `call recurse(rows=2, cols=2, row=1, col=2)` | — |
| 45 | `return recurse` | `0` |
| 46 | `call recurse(rows=2, cols=2, row=2, col=2)` | — |
| 47 | `return recurse` | `0` |
| 48 | `return recurse` | `1` |
| 49 | `call recurse(rows=2, cols=2, row=0, col=2)` | — |
| 50 | `return recurse` | `0` |
| 51 | `call recurse(rows=2, cols=2, row=1, col=2)` | — |
| 52 | `return recurse` | `0` |
| 53 | `return recurse` | `1` |
| 54 | `call recurse(rows=2, cols=2, row=1, col=0)` | — |
| 55 | `call recurse(rows=2, cols=2, row=2, col=0)` | — |
| 56 | `return recurse` | `0` |
| 57 | `call recurse(rows=2, cols=2, row=1, col=1)` | — |
| 58 | `call recurse(rows=2, cols=2, row=2, col=1)` | — |
| 59 | `return recurse` | `0` |
| 60 | `call recurse(rows=2, cols=2, row=1, col=2)` | — |
| 61 | `return recurse` | `0` |
| 62 | `call recurse(rows=2, cols=2, row=2, col=2)` | — |
| 63 | `return recurse` | `0` |
| 64 | `return recurse` | `1` |
| 65 | `call recurse(rows=2, cols=2, row=2, col=1)` | — |
| 66 | `return recurse` | `0` |
| 67 | `return recurse` | `1` |
| 68 | `call recurse(rows=2, cols=2, row=1, col=1)` | — |
| 69 | `call recurse(rows=2, cols=2, row=2, col=1)` | — |
| 70 | `return recurse` | `0` |
| 71 | `call recurse(rows=2, cols=2, row=1, col=2)` | — |
| 72 | `return recurse` | `0` |
| 73 | `call recurse(rows=2, cols=2, row=2, col=2)` | — |
| 74 | `return recurse` | `0` |
| 75 | `return recurse` | `1` |
| 76 | `return solveRecursive` | `4` |

Final result: **`4`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(rows=2, cols=2, row=0, col=0)` | — |
| 3 | `call memoHelper(rows=2, cols=2, row=1, col=0)` | — |
| 4 | `call memoHelper(rows=2, cols=2, row=2, col=0)` | — |
| 5 | `return memoHelper` | `0` |
| 6 | `call memoHelper(rows=2, cols=2, row=1, col=1)` | — |
| 7 | `call memoHelper(rows=2, cols=2, row=2, col=1)` | — |
| 8 | `return memoHelper` | `0` |
| 9 | `call memoHelper(rows=2, cols=2, row=1, col=2)` | — |
| 10 | `return memoHelper` | `0` |
| 11 | `call memoHelper(rows=2, cols=2, row=2, col=2)` | — |
| 12 | `return memoHelper` | `0` |
| 13 | `return memoHelper` | `1` |
| 14 | `call memoHelper(rows=2, cols=2, row=2, col=1)` | — |
| 15 | `return memoHelper` | `0` |
| 16 | `return memoHelper` | `1` |
| 17 | `call memoHelper(rows=2, cols=2, row=0, col=1)` | — |
| 18 | `call memoHelper(rows=2, cols=2, row=1, col=1)` | — |
| 19 | `memo hit` | `reuse saved answer` |
| 20 | `return memoHelper` | `1` |
| 21 | `call memoHelper(rows=2, cols=2, row=0, col=2)` | — |
| 22 | `return memoHelper` | `0` |
| 23 | `call memoHelper(rows=2, cols=2, row=1, col=2)` | — |
| 24 | `return memoHelper` | `0` |
| 25 | `return memoHelper` | `1` |
| 26 | `call memoHelper(rows=2, cols=2, row=1, col=1)` | — |
| 27 | `memo hit` | `reuse saved answer` |
| 28 | `return memoHelper` | `1` |
| 29 | `return memoHelper` | `2` |
| 30 | `call memoHelper(rows=2, cols=2, row=0, col=1)` | — |
| 31 | `memo hit` | `reuse saved answer` |
| 32 | `return memoHelper` | `1` |
| 33 | `call memoHelper(rows=2, cols=2, row=1, col=0)` | — |
| 34 | `memo hit` | `reuse saved answer` |
| 35 | `return memoHelper` | `1` |
| 36 | `call memoHelper(rows=2, cols=2, row=1, col=1)` | — |
| 37 | `memo hit` | `reuse saved answer` |
| 38 | `return memoHelper` | `1` |
| 39 | `return solveMemo` | `4` |

Final result: **`4`**.

## Tabulated

Work from bottom-right to top-left. Track the maximum side and return its square as area.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[1][1]` | `1` |
| 3 | `dp[1][0]` | `1` |
| 4 | `dp[0][1]` | `1` |
| 5 | `dp[0][0]` | `2` |

Final result: **`4`**.

## Optimized

The runnable API accepts []string for readable ASCII matrix literals; LeetCode’s [][]byte can use the same indexing recurrence. Save the old below value before overwriting it so it becomes the next diagonal.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `cols` | `2` |
| 3 | `best` | `0` |
| 4 | `diagonal` | `0` |
| 5 | `below` | `0` |
| 6 | `dp[1]` | `1` |
| 7 | `best` | `1` |
| 8 | `diagonal` | `0` |
| 9 | `below` | `0` |
| 10 | `dp[0]` | `1` |
| 11 | `best` | `1` |
| 12 | `diagonal` | `0` |
| 13 | `diagonal` | `0` |
| 14 | `below` | `1` |
| 15 | `dp[1]` | `1` |
| 16 | `best` | `1` |
| 17 | `diagonal` | `1` |
| 18 | `below` | `1` |
| 19 | `dp[0]` | `2` |
| 20 | `best` | `2` |
| 21 | `diagonal` | `1` |

Final result: **`4`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
