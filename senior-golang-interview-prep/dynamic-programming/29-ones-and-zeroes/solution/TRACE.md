# Q29. 474. Ones and Zeroes — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]string{"0","1","01"},1,1
```

Expected result: `2`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive(m=1, n=1)` | — |
| 2 | `call recurse(index=0, z=1, o=1)` | — |
| 3 | `call recurse(index=1, z=1, o=1)` | — |
| 4 | `call recurse(index=2, z=1, o=1)` | — |
| 5 | `call recurse(index=3, z=1, o=1)` | — |
| 6 | `return recurse` | `0` |
| 7 | `call recurse(index=3, z=0, o=0)` | — |
| 8 | `return recurse` | `0` |
| 9 | `return recurse` | `1` |
| 10 | `call recurse(index=2, z=1, o=0)` | — |
| 11 | `call recurse(index=3, z=1, o=0)` | — |
| 12 | `return recurse` | `0` |
| 13 | `return recurse` | `0` |
| 14 | `return recurse` | `1` |
| 15 | `call recurse(index=1, z=0, o=1)` | — |
| 16 | `call recurse(index=2, z=0, o=1)` | — |
| 17 | `call recurse(index=3, z=0, o=1)` | — |
| 18 | `return recurse` | `0` |
| 19 | `return recurse` | `0` |
| 20 | `call recurse(index=2, z=0, o=0)` | — |
| 21 | `call recurse(index=3, z=0, o=0)` | — |
| 22 | `return recurse` | `0` |
| 23 | `return recurse` | `0` |
| 24 | `return recurse` | `1` |
| 25 | `return recurse` | `2` |
| 26 | `return solveRecursive` | `2` |

Final result: **`2`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo(m=1, n=1)` | — |
| 2 | `call memoHelper(index=0, z=1, o=1)` | — |
| 3 | `call memoHelper(index=1, z=1, o=1)` | — |
| 4 | `call memoHelper(index=2, z=1, o=1)` | — |
| 5 | `call memoHelper(index=3, z=1, o=1)` | — |
| 6 | `return memoHelper` | `0` |
| 7 | `call memoHelper(index=3, z=0, o=0)` | — |
| 8 | `return memoHelper` | `0` |
| 9 | `return memoHelper` | `1` |
| 10 | `call memoHelper(index=2, z=1, o=0)` | — |
| 11 | `call memoHelper(index=3, z=1, o=0)` | — |
| 12 | `return memoHelper` | `0` |
| 13 | `return memoHelper` | `0` |
| 14 | `return memoHelper` | `1` |
| 15 | `call memoHelper(index=1, z=0, o=1)` | — |
| 16 | `call memoHelper(index=2, z=0, o=1)` | — |
| 17 | `call memoHelper(index=3, z=0, o=1)` | — |
| 18 | `return memoHelper` | `0` |
| 19 | `return memoHelper` | `0` |
| 20 | `call memoHelper(index=2, z=0, o=0)` | — |
| 21 | `call memoHelper(index=3, z=0, o=0)` | — |
| 22 | `return memoHelper` | `0` |
| 23 | `return memoHelper` | `0` |
| 24 | `return memoHelper` | `1` |
| 25 | `return memoHelper` | `2` |
| 26 | `return solveMemo` | `2` |

Final result: **`2`**.

## Tabulated

Build item layers. The compressed version descends both budgets so one string cannot be selected twice.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[1][0][0]` | `0` |
| 3 | `dp[1][0][1]` | `0` |
| 4 | `dp[1][1][0]` | `0` |
| 5 | `dp[1][1][0]` | `1` |
| 6 | `dp[1][1][1]` | `0` |
| 7 | `dp[1][1][1]` | `1` |
| 8 | `dp[2][0][0]` | `0` |
| 9 | `dp[2][0][1]` | `0` |
| 10 | `dp[2][0][1]` | `1` |
| 11 | `dp[2][1][0]` | `1` |
| 12 | `dp[2][1][1]` | `1` |
| 13 | `dp[2][1][1]` | `2` |
| 14 | `dp[3][0][0]` | `0` |
| 15 | `dp[3][0][1]` | `1` |
| 16 | `dp[3][1][0]` | `1` |
| 17 | `dp[3][1][1]` | `2` |
| 18 | `dp[3][1][1]` | `2` |

Final result: **`2`**.

## Optimized

L is total characters and k is the number of strings. Precomputed costs consume O(k) in every implementation; the final table uses O(m*n) cells when both budgets are positive.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `items` | `[{1 0} {0 1} {1 1}]` |
| 3 | `dp[1][1]` | `1` |
| 4 | `dp[1][0]` | `1` |
| 5 | `dp[1][1]` | `2` |
| 6 | `dp[0][1]` | `1` |
| 7 | `dp[1][1]` | `2` |

Final result: **`2`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
