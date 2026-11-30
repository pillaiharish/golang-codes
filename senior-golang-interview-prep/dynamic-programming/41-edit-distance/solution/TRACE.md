# Q41. 72. Edit Distance — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
"cat","cut"
```

Expected result: `1`.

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
| 11 | `call recurse(firstIndex=3, secondIndex=2)` | — |
| 12 | `return recurse` | `1` |
| 13 | `return recurse` | `1` |
| 14 | `call recurse(firstIndex=1, secondIndex=2)` | — |
| 15 | `call recurse(firstIndex=2, secondIndex=2)` | — |
| 16 | `call recurse(firstIndex=3, secondIndex=3)` | — |
| 17 | `return recurse` | `0` |
| 18 | `return recurse` | `0` |
| 19 | `call recurse(firstIndex=1, secondIndex=3)` | — |
| 20 | `return recurse` | `2` |
| 21 | `call recurse(firstIndex=2, secondIndex=3)` | — |
| 22 | `return recurse` | `1` |
| 23 | `return recurse` | `1` |
| 24 | `call recurse(firstIndex=2, secondIndex=2)` | — |
| 25 | `call recurse(firstIndex=3, secondIndex=3)` | — |
| 26 | `return recurse` | `0` |
| 27 | `return recurse` | `0` |
| 28 | `return recurse` | `1` |
| 29 | `return recurse` | `1` |
| 30 | `return solveRecursive` | `1` |

Final result: **`1`**.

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
| 11 | `call memoHelper(firstIndex=3, secondIndex=2)` | — |
| 12 | `return memoHelper` | `1` |
| 13 | `return memoHelper` | `1` |
| 14 | `call memoHelper(firstIndex=1, secondIndex=2)` | — |
| 15 | `call memoHelper(firstIndex=2, secondIndex=2)` | — |
| 16 | `memo hit` | `reuse saved answer` |
| 17 | `return memoHelper` | `0` |
| 18 | `call memoHelper(firstIndex=1, secondIndex=3)` | — |
| 19 | `return memoHelper` | `2` |
| 20 | `call memoHelper(firstIndex=2, secondIndex=3)` | — |
| 21 | `return memoHelper` | `1` |
| 22 | `return memoHelper` | `1` |
| 23 | `call memoHelper(firstIndex=2, secondIndex=2)` | — |
| 24 | `memo hit` | `reuse saved answer` |
| 25 | `return memoHelper` | `0` |
| 26 | `return memoHelper` | `1` |
| 27 | `return memoHelper` | `1` |
| 28 | `return solveMemo` | `1` |

Final result: **`1`**.

## Tabulated

The table uses prefixes: first row/column are edit counts from/to an empty string.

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
| 14 | `dp[2][2]` | `1` |
| 15 | `dp[2][3]` | `2` |
| 16 | `dp[3][1]` | `2` |
| 17 | `dp[3][2]` | `2` |
| 18 | `dp[3][3]` | `1` |

Final result: **`1`**.

## Optimized

The cost is symmetric, so the shorter string can be the column axis. Save the old diagonal before overwriting dp[j]. Reconstructing the edit sequence requires retaining parents or a reconstruction algorithm, beyond this distance-only API.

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
| 23 | `dp[2]` | `1` |
| 24 | `diagonal` | `1` |
| 25 | `old` | `2` |
| 26 | `dp[3]` | `2` |
| 27 | `diagonal` | `2` |
| 28 | `diagonal` | `2` |
| 29 | `dp[0]` | `3` |
| 30 | `old` | `1` |
| 31 | `dp[1]` | `2` |
| 32 | `diagonal` | `1` |
| 33 | `old` | `1` |
| 34 | `dp[2]` | `2` |
| 35 | `diagonal` | `1` |
| 36 | `old` | `2` |
| 37 | `dp[3]` | `1` |
| 38 | `diagonal` | `2` |

Final result: **`1`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
