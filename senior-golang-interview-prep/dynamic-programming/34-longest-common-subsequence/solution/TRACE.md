# Q34. 1143. Longest Common Subsequence — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
"abc","ac"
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
| 5 | `call recurse(firstIndex=3, secondIndex=2)` | — |
| 6 | `return recurse` | `0` |
| 7 | `return recurse` | `1` |
| 8 | `call recurse(firstIndex=1, secondIndex=2)` | — |
| 9 | `return recurse` | `0` |
| 10 | `return recurse` | `1` |
| 11 | `return recurse` | `2` |
| 12 | `return solveRecursive` | `2` |

Final result: **`2`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(firstIndex=0, secondIndex=0)` | — |
| 3 | `call memoHelper(firstIndex=1, secondIndex=1)` | — |
| 4 | `call memoHelper(firstIndex=2, secondIndex=1)` | — |
| 5 | `call memoHelper(firstIndex=3, secondIndex=2)` | — |
| 6 | `return memoHelper` | `0` |
| 7 | `return memoHelper` | `1` |
| 8 | `call memoHelper(firstIndex=1, secondIndex=2)` | — |
| 9 | `return memoHelper` | `0` |
| 10 | `return memoHelper` | `1` |
| 11 | `return memoHelper` | `2` |
| 12 | `return solveMemo` | `2` |

Final result: **`2`**.

## Tabulated

The table uses prefix lengths. Fill row by row; equal last characters use the previous diagonal.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[1][1]` | `1` |
| 3 | `dp[1][2]` | `1` |
| 4 | `dp[2][1]` | `1` |
| 5 | `dp[2][2]` | `1` |
| 6 | `dp[3][1]` | `1` |
| 7 | `dp[3][2]` | `2` |

Final result: **`2`**.

## Optimized

Use the shorter input as the column axis. Save dp[j] before overwriting it so the next iteration receives the old diagonal. Length-only compression does not retain enough information for straightforward reconstruction.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `diagonal` | `0` |
| 3 | `old` | `0` |
| 4 | `dp[1]` | `1` |
| 5 | `diagonal` | `0` |
| 6 | `old` | `0` |
| 7 | `dp[2]` | `1` |
| 8 | `diagonal` | `0` |
| 9 | `diagonal` | `0` |
| 10 | `old` | `1` |
| 11 | `dp[1]` | `1` |
| 12 | `diagonal` | `1` |
| 13 | `old` | `1` |
| 14 | `dp[2]` | `1` |
| 15 | `diagonal` | `1` |
| 16 | `diagonal` | `0` |
| 17 | `old` | `1` |
| 18 | `dp[1]` | `1` |
| 19 | `diagonal` | `1` |
| 20 | `old` | `1` |
| 21 | `dp[2]` | `2` |
| 22 | `diagonal` | `1` |

Final result: **`2`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
