# Q42. 115. Distinct Subsequences — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
"aaaa","aa"
```

Expected result: `6`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(firstIndex=0, secondIndex=0)` | — |
| 3 | `call recurse(firstIndex=1, secondIndex=0)` | — |
| 4 | `call recurse(firstIndex=2, secondIndex=0)` | — |
| 5 | `call recurse(firstIndex=3, secondIndex=0)` | — |
| 6 | `return recurse` | `0` |
| 7 | `call recurse(firstIndex=3, secondIndex=1)` | — |
| 8 | `call recurse(firstIndex=4, secondIndex=1)` | — |
| 9 | `return recurse` | `0` |
| 10 | `call recurse(firstIndex=4, secondIndex=2)` | — |
| 11 | `return recurse` | `1` |
| 12 | `return recurse` | `1` |
| 13 | `return recurse` | `1` |
| 14 | `call recurse(firstIndex=2, secondIndex=1)` | — |
| 15 | `call recurse(firstIndex=3, secondIndex=1)` | — |
| 16 | `call recurse(firstIndex=4, secondIndex=1)` | — |
| 17 | `return recurse` | `0` |
| 18 | `call recurse(firstIndex=4, secondIndex=2)` | — |
| 19 | `return recurse` | `1` |
| 20 | `return recurse` | `1` |
| 21 | `call recurse(firstIndex=3, secondIndex=2)` | — |
| 22 | `return recurse` | `1` |
| 23 | `return recurse` | `2` |
| 24 | `return recurse` | `3` |
| 25 | `call recurse(firstIndex=1, secondIndex=1)` | — |
| 26 | `call recurse(firstIndex=2, secondIndex=1)` | — |
| 27 | `call recurse(firstIndex=3, secondIndex=1)` | — |
| 28 | `call recurse(firstIndex=4, secondIndex=1)` | — |
| 29 | `return recurse` | `0` |
| 30 | `call recurse(firstIndex=4, secondIndex=2)` | — |
| 31 | `return recurse` | `1` |
| 32 | `return recurse` | `1` |
| 33 | `call recurse(firstIndex=3, secondIndex=2)` | — |
| 34 | `return recurse` | `1` |
| 35 | `return recurse` | `2` |
| 36 | `call recurse(firstIndex=2, secondIndex=2)` | — |
| 37 | `return recurse` | `1` |
| 38 | `return recurse` | `3` |
| 39 | `return recurse` | `6` |
| 40 | `return solveRecursive` | `6` |

Final result: **`6`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(firstIndex=0, secondIndex=0)` | — |
| 3 | `call memoHelper(firstIndex=1, secondIndex=0)` | — |
| 4 | `call memoHelper(firstIndex=2, secondIndex=0)` | — |
| 5 | `call memoHelper(firstIndex=3, secondIndex=0)` | — |
| 6 | `return memoHelper` | `0` |
| 7 | `call memoHelper(firstIndex=3, secondIndex=1)` | — |
| 8 | `call memoHelper(firstIndex=4, secondIndex=1)` | — |
| 9 | `return memoHelper` | `0` |
| 10 | `call memoHelper(firstIndex=4, secondIndex=2)` | — |
| 11 | `return memoHelper` | `1` |
| 12 | `return memoHelper` | `1` |
| 13 | `return memoHelper` | `1` |
| 14 | `call memoHelper(firstIndex=2, secondIndex=1)` | — |
| 15 | `call memoHelper(firstIndex=3, secondIndex=1)` | — |
| 16 | `memo hit` | `reuse saved answer` |
| 17 | `return memoHelper` | `1` |
| 18 | `call memoHelper(firstIndex=3, secondIndex=2)` | — |
| 19 | `return memoHelper` | `1` |
| 20 | `return memoHelper` | `2` |
| 21 | `return memoHelper` | `3` |
| 22 | `call memoHelper(firstIndex=1, secondIndex=1)` | — |
| 23 | `call memoHelper(firstIndex=2, secondIndex=1)` | — |
| 24 | `memo hit` | `reuse saved answer` |
| 25 | `return memoHelper` | `2` |
| 26 | `call memoHelper(firstIndex=2, secondIndex=2)` | — |
| 27 | `return memoHelper` | `1` |
| 28 | `return memoHelper` | `3` |
| 29 | `return memoHelper` | `6` |
| 30 | `return solveMemo` | `6` |

Final result: **`6`**.

## Tabulated

The table counts prefix matches and initializes the empty-target column to 1. In 1D, update target positions backward.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0][0]` | `1` |
| 3 | `dp[1][0]` | `1` |
| 4 | `dp[2][0]` | `1` |
| 5 | `dp[3][0]` | `1` |
| 6 | `dp[4][0]` | `1` |
| 7 | `dp[1][1]` | `0` |
| 8 | `dp[1][1]` | `1` |
| 9 | `dp[1][2]` | `0` |
| 10 | `dp[1][2]` | `0` |
| 11 | `dp[2][1]` | `1` |
| 12 | `dp[2][1]` | `2` |
| 13 | `dp[2][2]` | `0` |
| 14 | `dp[2][2]` | `1` |
| 15 | `dp[3][1]` | `2` |
| 16 | `dp[3][1]` | `3` |
| 17 | `dp[3][2]` | `1` |
| 18 | `dp[3][2]` | `3` |
| 19 | `dp[4][1]` | `3` |
| 20 | `dp[4][1]` | `4` |
| 21 | `dp[4][2]` | `3` |
| 22 | `dp[4][2]` | `6` |

Final result: **`6`**.

## Optimized

Here m=len(s), n=len(t). Update target indices downward so one source character cannot be reused in the same iteration. big.Int digit sizes affect the listed arithmetic/storage bounds; convert only the final 32-bit-bounded answer.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `dp[0]` | `1` |
| 3 | `dp[2]` | `0` |
| 4 | `dp[1]` | `1` |
| 5 | `dp[2]` | `1` |
| 6 | `dp[1]` | `2` |
| 7 | `dp[2]` | `3` |
| 8 | `dp[1]` | `3` |
| 9 | `dp[2]` | `6` |
| 10 | `dp[1]` | `4` |

Final result: **`6`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
