# Q30. 1049. Last Stone Weight II — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{1,2,4}
```

Expected result: `1`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(index=0, left=3)` | — |
| 3 | `call recurse(index=1, left=3)` | — |
| 4 | `call recurse(index=2, left=3)` | — |
| 5 | `call recurse(index=3, left=3)` | — |
| 6 | `return recurse` | `0` |
| 7 | `return recurse` | `0` |
| 8 | `call recurse(index=2, left=1)` | — |
| 9 | `call recurse(index=3, left=1)` | — |
| 10 | `return recurse` | `0` |
| 11 | `return recurse` | `0` |
| 12 | `return recurse` | `2` |
| 13 | `call recurse(index=1, left=2)` | — |
| 14 | `call recurse(index=2, left=2)` | — |
| 15 | `call recurse(index=3, left=2)` | — |
| 16 | `return recurse` | `0` |
| 17 | `return recurse` | `0` |
| 18 | `call recurse(index=2, left=0)` | — |
| 19 | `call recurse(index=3, left=0)` | — |
| 20 | `return recurse` | `0` |
| 21 | `return recurse` | `0` |
| 22 | `return recurse` | `2` |
| 23 | `return recurse` | `3` |
| 24 | `return solveRecursive` | `1` |

Final result: **`1`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(index=0, left=3)` | — |
| 3 | `call memoHelper(index=1, left=3)` | — |
| 4 | `call memoHelper(index=2, left=3)` | — |
| 5 | `call memoHelper(index=3, left=3)` | — |
| 6 | `return memoHelper` | `0` |
| 7 | `return memoHelper` | `0` |
| 8 | `call memoHelper(index=2, left=1)` | — |
| 9 | `call memoHelper(index=3, left=1)` | — |
| 10 | `return memoHelper` | `0` |
| 11 | `return memoHelper` | `0` |
| 12 | `return memoHelper` | `2` |
| 13 | `call memoHelper(index=1, left=2)` | — |
| 14 | `call memoHelper(index=2, left=2)` | — |
| 15 | `call memoHelper(index=3, left=2)` | — |
| 16 | `return memoHelper` | `0` |
| 17 | `return memoHelper` | `0` |
| 18 | `call memoHelper(index=2, left=0)` | — |
| 19 | `call memoHelper(index=3, left=0)` | — |
| 20 | `return memoHelper` | `0` |
| 21 | `return memoHelper` | `0` |
| 22 | `return memoHelper` | `2` |
| 23 | `return memoHelper` | `3` |
| 24 | `return solveMemo` | `1` |

Final result: **`1`**.

## Tabulated

Aim for capacity sum/2, then return sum-2*best. Descend capacities in the compressed version.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[1][0]` | `0` |
| 3 | `dp[1][1]` | `0` |
| 4 | `dp[1][1]` | `1` |
| 5 | `dp[1][2]` | `0` |
| 6 | `dp[1][2]` | `1` |
| 7 | `dp[1][3]` | `0` |
| 8 | `dp[1][3]` | `1` |
| 9 | `dp[2][0]` | `0` |
| 10 | `dp[2][1]` | `1` |
| 11 | `dp[2][2]` | `1` |
| 12 | `dp[2][2]` | `2` |
| 13 | `dp[2][3]` | `1` |
| 14 | `dp[2][3]` | `3` |
| 15 | `dp[3][0]` | `0` |
| 16 | `dp[3][1]` | `1` |
| 17 | `dp[3][2]` | `2` |
| 18 | `dp[3][3]` | `3` |

Final result: **`1`**.

## Optimized

Descending capacity ensures each stone is selected at most once. The table stores the maximum used weight under a capacity, so an all-zero initialization is valid.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `s` | `7` |
| 3 | `target` | `3` |
| 4 | `dp[3]` | `1` |
| 5 | `dp[2]` | `1` |
| 6 | `dp[1]` | `1` |
| 7 | `dp[3]` | `3` |
| 8 | `dp[2]` | `2` |

Final result: **`1`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
