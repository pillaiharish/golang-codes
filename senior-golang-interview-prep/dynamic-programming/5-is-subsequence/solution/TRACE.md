# Q5. 392. Is Subsequence — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
"ace", "abcde"
```

Expected result: `true`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(index=0, otherIndex=0)` | — |
| 3 | `call recurse(index=0, otherIndex=1)` | — |
| 4 | `call recurse(index=0, otherIndex=2)` | — |
| 5 | `call recurse(index=0, otherIndex=3)` | — |
| 6 | `call recurse(index=0, otherIndex=4)` | — |
| 7 | `call recurse(index=0, otherIndex=5)` | — |
| 8 | `return recurse` | `false` |
| 9 | `return recurse` | `false` |
| 10 | `return recurse` | `false` |
| 11 | `return recurse` | `false` |
| 12 | `return recurse` | `false` |
| 13 | `call recurse(index=1, otherIndex=1)` | — |
| 14 | `call recurse(index=1, otherIndex=2)` | — |
| 15 | `call recurse(index=1, otherIndex=3)` | — |
| 16 | `call recurse(index=1, otherIndex=4)` | — |
| 17 | `call recurse(index=1, otherIndex=5)` | — |
| 18 | `return recurse` | `false` |
| 19 | `return recurse` | `false` |
| 20 | `return recurse` | `false` |
| 21 | `call recurse(index=2, otherIndex=3)` | — |
| 22 | `call recurse(index=2, otherIndex=4)` | — |
| 23 | `call recurse(index=2, otherIndex=5)` | — |
| 24 | `return recurse` | `false` |
| 25 | `call recurse(index=3, otherIndex=5)` | — |
| 26 | `return recurse` | `true` |
| 27 | `return recurse` | `true` |
| 28 | `return recurse` | `true` |
| 29 | `return recurse` | `true` |
| 30 | `return recurse` | `true` |
| 31 | `return recurse` | `true` |
| 32 | `return solveRecursive` | `true` |

Final result: **`true`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(index=0, otherIndex=0)` | — |
| 3 | `call memoHelper(index=0, otherIndex=1)` | — |
| 4 | `call memoHelper(index=0, otherIndex=2)` | — |
| 5 | `call memoHelper(index=0, otherIndex=3)` | — |
| 6 | `call memoHelper(index=0, otherIndex=4)` | — |
| 7 | `call memoHelper(index=0, otherIndex=5)` | — |
| 8 | `return memoHelper` | `false` |
| 9 | `return memoHelper` | `false` |
| 10 | `return memoHelper` | `false` |
| 11 | `return memoHelper` | `false` |
| 12 | `return memoHelper` | `false` |
| 13 | `call memoHelper(index=1, otherIndex=1)` | — |
| 14 | `call memoHelper(index=1, otherIndex=2)` | — |
| 15 | `call memoHelper(index=1, otherIndex=3)` | — |
| 16 | `call memoHelper(index=1, otherIndex=4)` | — |
| 17 | `call memoHelper(index=1, otherIndex=5)` | — |
| 18 | `return memoHelper` | `false` |
| 19 | `return memoHelper` | `false` |
| 20 | `return memoHelper` | `false` |
| 21 | `call memoHelper(index=2, otherIndex=3)` | — |
| 22 | `call memoHelper(index=2, otherIndex=4)` | — |
| 23 | `call memoHelper(index=2, otherIndex=5)` | — |
| 24 | `return memoHelper` | `false` |
| 25 | `call memoHelper(index=3, otherIndex=5)` | — |
| 26 | `return memoHelper` | `true` |
| 27 | `return memoHelper` | `true` |
| 28 | `return memoHelper` | `true` |
| 29 | `return memoHelper` | `true` |
| 30 | `return memoHelper` | `true` |
| 31 | `return memoHelper` | `true` |
| 32 | `return solveMemo` | `true` |

Final result: **`true`**.

## Tabulated

The table uses prefixes: dp[i][j] matches s[:i] inside t[:j]. Initialize the empty source row to true.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0][0]` | `true` |
| 3 | `dp[0][1]` | `true` |
| 4 | `dp[0][2]` | `true` |
| 5 | `dp[0][3]` | `true` |
| 6 | `dp[0][4]` | `true` |
| 7 | `dp[0][5]` | `true` |
| 8 | `dp[1][1]` | `true` |
| 9 | `dp[1][2]` | `true` |
| 10 | `dp[1][3]` | `true` |
| 11 | `dp[1][4]` | `true` |
| 12 | `dp[1][5]` | `true` |
| 13 | `dp[2][1]` | `false` |
| 14 | `dp[2][2]` | `false` |
| 15 | `dp[2][3]` | `true` |
| 16 | `dp[2][4]` | `true` |
| 17 | `dp[2][5]` | `true` |
| 18 | `dp[3][1]` | `false` |
| 19 | `dp[3][2]` | `false` |
| 20 | `dp[3][3]` | `false` |
| 21 | `dp[3][4]` | `false` |
| 22 | `dp[3][5]` | `true` |

Final result: **`true`**.

## Optimized

m=len(s), n=len(t); the optimized method is a simpler two-pointer algorithm, not a compressed DP. Strings use ASCII bytes under the statement’s constraints.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `index` | `0` |

Final result: **`true`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
