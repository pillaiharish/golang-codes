# Q40. 516. Longest Palindromic Subsequence — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
"bbbab"
```

Expected result: `4`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(left=0, right=4)` | — |
| 3 | `call recurse(left=1, right=3)` | — |
| 4 | `call recurse(left=2, right=3)` | — |
| 5 | `call recurse(left=3, right=3)` | — |
| 6 | `return recurse` | `1` |
| 7 | `call recurse(left=2, right=2)` | — |
| 8 | `return recurse` | `1` |
| 9 | `return recurse` | `1` |
| 10 | `call recurse(left=1, right=2)` | — |
| 11 | `call recurse(left=2, right=1)` | — |
| 12 | `return recurse` | `0` |
| 13 | `return recurse` | `2` |
| 14 | `return recurse` | `2` |
| 15 | `return recurse` | `4` |
| 16 | `return solveRecursive` | `4` |

Final result: **`4`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(left=0, right=4)` | — |
| 3 | `call memoHelper(left=1, right=3)` | — |
| 4 | `call memoHelper(left=2, right=3)` | — |
| 5 | `call memoHelper(left=3, right=3)` | — |
| 6 | `return memoHelper` | `1` |
| 7 | `call memoHelper(left=2, right=2)` | — |
| 8 | `return memoHelper` | `1` |
| 9 | `return memoHelper` | `1` |
| 10 | `call memoHelper(left=1, right=2)` | — |
| 11 | `call memoHelper(left=2, right=1)` | — |
| 12 | `return memoHelper` | `0` |
| 13 | `return memoHelper` | `2` |
| 14 | `return memoHelper` | `2` |
| 15 | `return memoHelper` | `4` |
| 16 | `return solveMemo` | `4` |

Final result: **`4`**.

## Tabulated

Move the left boundary backward and the right boundary forward so inner intervals are ready.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[4][4]` | `1` |
| 3 | `dp[3][3]` | `1` |
| 4 | `dp[3][4]` | `1` |
| 5 | `dp[2][2]` | `1` |
| 6 | `dp[2][3]` | `1` |
| 7 | `dp[2][4]` | `2` |
| 8 | `dp[2][4]` | `3` |
| 9 | `dp[1][1]` | `1` |
| 10 | `dp[1][2]` | `2` |
| 11 | `dp[1][3]` | `2` |
| 12 | `dp[1][4]` | `2` |
| 13 | `dp[1][4]` | `3` |
| 14 | `dp[0][0]` | `1` |
| 15 | `dp[0][1]` | `2` |
| 16 | `dp[0][2]` | `2` |
| 17 | `dp[0][2]` | `3` |
| 18 | `dp[0][3]` | `3` |
| 19 | `dp[0][4]` | `2` |
| 20 | `dp[0][4]` | `4` |

Final result: **`4`**.

## Optimized

Move the left boundary backward and right boundary forward. Save the old dp[r] for the next diagonal; dp[r-1] has already become the current-row value. This returns length only, not the chosen subsequence.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `n` | `5` |
| 3 | `diagonal` | `0` |
| 4 | `dp[4]` | `1` |
| 5 | `diagonal` | `0` |
| 6 | `dp[3]` | `1` |
| 7 | `below` | `1` |
| 8 | `dp[4]` | `1` |
| 9 | `diagonal` | `1` |
| 10 | `diagonal` | `0` |
| 11 | `dp[2]` | `1` |
| 12 | `below` | `1` |
| 13 | `dp[3]` | `1` |
| 14 | `diagonal` | `1` |
| 15 | `below` | `1` |
| 16 | `dp[4]` | `3` |
| 17 | `diagonal` | `1` |
| 18 | `diagonal` | `0` |
| 19 | `dp[1]` | `1` |
| 20 | `below` | `1` |
| 21 | `dp[2]` | `2` |
| 22 | `diagonal` | `1` |
| 23 | `below` | `1` |
| 24 | `dp[3]` | `2` |
| 25 | `diagonal` | `1` |
| 26 | `below` | `3` |
| 27 | `dp[4]` | `3` |
| 28 | `diagonal` | `3` |
| 29 | `diagonal` | `0` |
| 30 | `dp[0]` | `1` |
| 31 | `below` | `1` |
| 32 | `dp[1]` | `2` |
| 33 | `diagonal` | `1` |
| 34 | `below` | `2` |
| 35 | `dp[2]` | `3` |
| 36 | `diagonal` | `2` |
| 37 | `below` | `2` |
| 38 | `dp[3]` | `3` |
| 39 | `diagonal` | `2` |
| 40 | `below` | `3` |
| 41 | `dp[4]` | `4` |
| 42 | `diagonal` | `3` |

Final result: **`4`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
