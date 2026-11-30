# Q24. 322. Coin Change — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{1,3,4},6
```

Expected result: `2`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive(amount=6)` | — |
| 2 | `call recurse(inf=7, amountLeft=6)` | — |
| 3 | `call recurse(inf=7, amountLeft=5)` | — |
| 4 | `call recurse(inf=7, amountLeft=4)` | — |
| 5 | `call recurse(inf=7, amountLeft=3)` | — |
| 6 | `call recurse(inf=7, amountLeft=2)` | — |
| 7 | `call recurse(inf=7, amountLeft=1)` | — |
| 8 | `call recurse(inf=7, amountLeft=0)` | — |
| 9 | `return recurse` | `0` |
| 10 | `return recurse` | `1` |
| 11 | `return recurse` | `2` |
| 12 | `call recurse(inf=7, amountLeft=0)` | — |
| 13 | `return recurse` | `0` |
| 14 | `return recurse` | `1` |
| 15 | `call recurse(inf=7, amountLeft=1)` | — |
| 16 | `call recurse(inf=7, amountLeft=0)` | — |
| 17 | `return recurse` | `0` |
| 18 | `return recurse` | `1` |
| 19 | `call recurse(inf=7, amountLeft=0)` | — |
| 20 | `return recurse` | `0` |
| 21 | `return recurse` | `1` |
| 22 | `call recurse(inf=7, amountLeft=2)` | — |
| 23 | `call recurse(inf=7, amountLeft=1)` | — |
| 24 | `call recurse(inf=7, amountLeft=0)` | — |
| 25 | `return recurse` | `0` |
| 26 | `return recurse` | `1` |
| 27 | `return recurse` | `2` |
| 28 | `call recurse(inf=7, amountLeft=1)` | — |
| 29 | `call recurse(inf=7, amountLeft=0)` | — |
| 30 | `return recurse` | `0` |
| 31 | `return recurse` | `1` |
| 32 | `return recurse` | `2` |
| 33 | `call recurse(inf=7, amountLeft=3)` | — |
| 34 | `call recurse(inf=7, amountLeft=2)` | — |
| 35 | `call recurse(inf=7, amountLeft=1)` | — |
| 36 | `call recurse(inf=7, amountLeft=0)` | — |
| 37 | `return recurse` | `0` |
| 38 | `return recurse` | `1` |
| 39 | `return recurse` | `2` |
| 40 | `call recurse(inf=7, amountLeft=0)` | — |
| 41 | `return recurse` | `0` |
| 42 | `return recurse` | `1` |
| 43 | `call recurse(inf=7, amountLeft=2)` | — |
| 44 | `call recurse(inf=7, amountLeft=1)` | — |
| 45 | `call recurse(inf=7, amountLeft=0)` | — |
| 46 | `return recurse` | `0` |
| 47 | `return recurse` | `1` |
| 48 | `return recurse` | `2` |
| 49 | `return recurse` | `2` |
| 50 | `return solveRecursive` | `2` |

Final result: **`2`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo(amount=6)` | — |
| 2 | `call memoHelper(inf=7, amountLeft=6)` | — |
| 3 | `call memoHelper(inf=7, amountLeft=5)` | — |
| 4 | `call memoHelper(inf=7, amountLeft=4)` | — |
| 5 | `call memoHelper(inf=7, amountLeft=3)` | — |
| 6 | `call memoHelper(inf=7, amountLeft=2)` | — |
| 7 | `call memoHelper(inf=7, amountLeft=1)` | — |
| 8 | `call memoHelper(inf=7, amountLeft=0)` | — |
| 9 | `return memoHelper` | `0` |
| 10 | `return memoHelper` | `1` |
| 11 | `return memoHelper` | `2` |
| 12 | `call memoHelper(inf=7, amountLeft=0)` | — |
| 13 | `return memoHelper` | `0` |
| 14 | `return memoHelper` | `1` |
| 15 | `call memoHelper(inf=7, amountLeft=1)` | — |
| 16 | `memo hit` | `reuse saved answer` |
| 17 | `return memoHelper` | `1` |
| 18 | `call memoHelper(inf=7, amountLeft=0)` | — |
| 19 | `return memoHelper` | `0` |
| 20 | `return memoHelper` | `1` |
| 21 | `call memoHelper(inf=7, amountLeft=2)` | — |
| 22 | `memo hit` | `reuse saved answer` |
| 23 | `return memoHelper` | `2` |
| 24 | `call memoHelper(inf=7, amountLeft=1)` | — |
| 25 | `memo hit` | `reuse saved answer` |
| 26 | `return memoHelper` | `1` |
| 27 | `return memoHelper` | `2` |
| 28 | `call memoHelper(inf=7, amountLeft=3)` | — |
| 29 | `memo hit` | `reuse saved answer` |
| 30 | `return memoHelper` | `1` |
| 31 | `call memoHelper(inf=7, amountLeft=2)` | — |
| 32 | `memo hit` | `reuse saved answer` |
| 33 | `return memoHelper` | `2` |
| 34 | `return memoHelper` | `2` |
| 35 | `return solveMemo` | `2` |

Final result: **`2`**.

## Tabulated

Fill amounts upward. Do not add to the unreachable marker; return -1 when the target stays unreachable.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[1]` | `7` |
| 3 | `dp[1]` | `1` |
| 4 | `dp[2]` | `7` |
| 5 | `dp[2]` | `2` |
| 6 | `dp[3]` | `7` |
| 7 | `dp[3]` | `3` |
| 8 | `dp[3]` | `1` |
| 9 | `dp[4]` | `7` |
| 10 | `dp[4]` | `2` |
| 11 | `dp[4]` | `2` |
| 12 | `dp[4]` | `1` |
| 13 | `dp[5]` | `7` |
| 14 | `dp[5]` | `2` |
| 15 | `dp[5]` | `2` |
| 16 | `dp[5]` | `2` |
| 17 | `dp[6]` | `7` |
| 18 | `dp[6]` | `3` |
| 19 | `dp[6]` | `2` |
| 20 | `dp[6]` | `2` |

Final result: **`2`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
