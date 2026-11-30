# Q25. 518. Coin Change II — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{1,2},3
```

Expected result: `2`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive(amount=3)` | — |
| 2 | `call recurse(index=0, amountLeft=3)` | — |
| 3 | `call recurse(index=1, amountLeft=3)` | — |
| 4 | `call recurse(index=2, amountLeft=3)` | — |
| 5 | `return recurse` | `0` |
| 6 | `call recurse(index=1, amountLeft=1)` | — |
| 7 | `call recurse(index=2, amountLeft=1)` | — |
| 8 | `return recurse` | `0` |
| 9 | `return recurse` | `0` |
| 10 | `return recurse` | `0` |
| 11 | `call recurse(index=0, amountLeft=2)` | — |
| 12 | `call recurse(index=1, amountLeft=2)` | — |
| 13 | `call recurse(index=2, amountLeft=2)` | — |
| 14 | `return recurse` | `0` |
| 15 | `call recurse(index=1, amountLeft=0)` | — |
| 16 | `return recurse` | `1` |
| 17 | `return recurse` | `1` |
| 18 | `call recurse(index=0, amountLeft=1)` | — |
| 19 | `call recurse(index=1, amountLeft=1)` | — |
| 20 | `call recurse(index=2, amountLeft=1)` | — |
| 21 | `return recurse` | `0` |
| 22 | `return recurse` | `0` |
| 23 | `call recurse(index=0, amountLeft=0)` | — |
| 24 | `return recurse` | `1` |
| 25 | `return recurse` | `1` |
| 26 | `return recurse` | `2` |
| 27 | `return recurse` | `2` |
| 28 | `return solveRecursive` | `2` |

Final result: **`2`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo(amount=3)` | — |
| 2 | `call memoHelper(index=0, amountLeft=3)` | — |
| 3 | `call memoHelper(index=1, amountLeft=3)` | — |
| 4 | `call memoHelper(index=2, amountLeft=3)` | — |
| 5 | `return memoHelper` | `0` |
| 6 | `call memoHelper(index=1, amountLeft=1)` | — |
| 7 | `call memoHelper(index=2, amountLeft=1)` | — |
| 8 | `return memoHelper` | `0` |
| 9 | `return memoHelper` | `0` |
| 10 | `return memoHelper` | `0` |
| 11 | `call memoHelper(index=0, amountLeft=2)` | — |
| 12 | `call memoHelper(index=1, amountLeft=2)` | — |
| 13 | `call memoHelper(index=2, amountLeft=2)` | — |
| 14 | `return memoHelper` | `0` |
| 15 | `call memoHelper(index=1, amountLeft=0)` | — |
| 16 | `return memoHelper` | `1` |
| 17 | `return memoHelper` | `1` |
| 18 | `call memoHelper(index=0, amountLeft=1)` | — |
| 19 | `call memoHelper(index=1, amountLeft=1)` | — |
| 20 | `memo hit` | `reuse saved answer` |
| 21 | `return memoHelper` | `0` |
| 22 | `call memoHelper(index=0, amountLeft=0)` | — |
| 23 | `return memoHelper` | `1` |
| 24 | `return memoHelper` | `1` |
| 25 | `return memoHelper` | `2` |
| 26 | `return memoHelper` | `2` |
| 27 | `return solveMemo` | `2` |

Final result: **`2`**.

## Tabulated

Each row depends on the next coin row and its own smaller amounts. The optimized coin-outer loop counts combinations.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0][0]` | `1` |
| 3 | `dp[1][0]` | `1` |
| 4 | `dp[2][0]` | `1` |
| 5 | `dp[1][1]` | `0` |
| 6 | `dp[1][2]` | `0` |
| 7 | `dp[1][2]` | `1` |
| 8 | `dp[1][3]` | `0` |
| 9 | `dp[1][3]` | `0` |
| 10 | `dp[0][1]` | `0` |
| 11 | `dp[0][1]` | `1` |
| 12 | `dp[0][2]` | `1` |
| 13 | `dp[0][2]` | `2` |
| 14 | `dp[0][3]` | `0` |
| 15 | `dp[0][3]` | `2` |

Final result: **`2`**.

## Optimized

Denominations are distinct and positive. big.Int protects potentially large intermediate table counts even if the final answer fits 32 bits. Use Set/Add rather than copying big.Int values; bit length also contributes to arithmetic/storage cost.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `dp[0]` | `1` |
| 3 | `dp[1]` | `1` |
| 4 | `dp[2]` | `1` |
| 5 | `dp[3]` | `1` |
| 6 | `dp[2]` | `2` |
| 7 | `dp[3]` | `2` |

Final result: **`2`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
