# Q9. 121. Best Time to Buy and Sell Stock — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{5,2,6,1,4}
```

Expected result: `4`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call tradeRecursive(day=0, holding=0)` | — |
| 3 | `call tradeRecursive(day=1, holding=0)` | — |
| 4 | `call tradeRecursive(day=2, holding=0)` | — |
| 5 | `call tradeRecursive(day=3, holding=0)` | — |
| 6 | `call tradeRecursive(day=4, holding=0)` | — |
| 7 | `call tradeRecursive(day=5, holding=0)` | — |
| 8 | `return tradeRecursive` | `0` |
| 9 | `call tradeRecursive(day=5, holding=1)` | — |
| 10 | `return tradeRecursive` | `0` |
| 11 | `return tradeRecursive` | `0` |
| 12 | `call tradeRecursive(day=4, holding=1)` | — |
| 13 | `call tradeRecursive(day=5, holding=1)` | — |
| 14 | `return tradeRecursive` | `0` |
| 15 | `return tradeRecursive` | `4` |
| 16 | `return tradeRecursive` | `3` |
| 17 | `call tradeRecursive(day=3, holding=1)` | — |
| 18 | `call tradeRecursive(day=4, holding=1)` | — |
| 19 | `call tradeRecursive(day=5, holding=1)` | — |
| 20 | `return tradeRecursive` | `0` |
| 21 | `return tradeRecursive` | `4` |
| 22 | `return tradeRecursive` | `4` |
| 23 | `return tradeRecursive` | `3` |
| 24 | `call tradeRecursive(day=2, holding=1)` | — |
| 25 | `call tradeRecursive(day=3, holding=1)` | — |
| 26 | `call tradeRecursive(day=4, holding=1)` | — |
| 27 | `call tradeRecursive(day=5, holding=1)` | — |
| 28 | `return tradeRecursive` | `0` |
| 29 | `return tradeRecursive` | `4` |
| 30 | `return tradeRecursive` | `4` |
| 31 | `return tradeRecursive` | `6` |
| 32 | `return tradeRecursive` | `4` |
| 33 | `call tradeRecursive(day=1, holding=1)` | — |
| 34 | `call tradeRecursive(day=2, holding=1)` | — |
| 35 | `call tradeRecursive(day=3, holding=1)` | — |
| 36 | `call tradeRecursive(day=4, holding=1)` | — |
| 37 | `call tradeRecursive(day=5, holding=1)` | — |
| 38 | `return tradeRecursive` | `0` |
| 39 | `return tradeRecursive` | `4` |
| 40 | `return tradeRecursive` | `4` |
| 41 | `return tradeRecursive` | `6` |
| 42 | `return tradeRecursive` | `6` |
| 43 | `return tradeRecursive` | `4` |
| 44 | `return solveRecursive` | `4` |

Final result: **`4`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call tradeMemo(day=0, holding=0)` | — |
| 3 | `call tradeMemo(day=1, holding=0)` | — |
| 4 | `call tradeMemo(day=2, holding=0)` | — |
| 5 | `call tradeMemo(day=3, holding=0)` | — |
| 6 | `call tradeMemo(day=4, holding=0)` | — |
| 7 | `call tradeMemo(day=5, holding=0)` | — |
| 8 | `return tradeMemo` | `0` |
| 9 | `call tradeMemo(day=5, holding=1)` | — |
| 10 | `return tradeMemo` | `0` |
| 11 | `return tradeMemo` | `0` |
| 12 | `call tradeMemo(day=4, holding=1)` | — |
| 13 | `call tradeMemo(day=5, holding=1)` | — |
| 14 | `return tradeMemo` | `0` |
| 15 | `return tradeMemo` | `4` |
| 16 | `return tradeMemo` | `3` |
| 17 | `call tradeMemo(day=3, holding=1)` | — |
| 18 | `call tradeMemo(day=4, holding=1)` | — |
| 19 | `memo hit` | `reuse saved answer` |
| 20 | `return tradeMemo` | `4` |
| 21 | `return tradeMemo` | `4` |
| 22 | `return tradeMemo` | `3` |
| 23 | `call tradeMemo(day=2, holding=1)` | — |
| 24 | `call tradeMemo(day=3, holding=1)` | — |
| 25 | `memo hit` | `reuse saved answer` |
| 26 | `return tradeMemo` | `4` |
| 27 | `return tradeMemo` | `6` |
| 28 | `return tradeMemo` | `4` |
| 29 | `call tradeMemo(day=1, holding=1)` | — |
| 30 | `call tradeMemo(day=2, holding=1)` | — |
| 31 | `memo hit` | `reuse saved answer` |
| 32 | `return tradeMemo` | `6` |
| 33 | `return tradeMemo` | `6` |
| 34 | `return tradeMemo` | `4` |
| 35 | `return solveMemo` | `4` |

Final result: **`4`**.

## Tabulated

Fill days backward with two states: 0 means not holding, 1 means holding. Selling finishes the only transaction.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[4][0]` | `0` |
| 3 | `dp[4][1]` | `4` |
| 4 | `dp[3][0]` | `3` |
| 5 | `dp[3][1]` | `4` |
| 6 | `dp[2][0]` | `3` |
| 7 | `dp[2][1]` | `6` |
| 8 | `dp[1][0]` | `4` |
| 9 | `dp[1][1]` | `6` |
| 10 | `dp[0][0]` | `4` |
| 11 | `dp[0][1]` | `6` |

Final result: **`4`**.

## Optimized

With one transaction, every sale only needs the cheapest earlier buying price. The optimized scan checks profit before updating the minimum, keeping buy-before-sell explicit. No profitable trade returns zero.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `lowestPrice` | `5` |
| 3 | `bestProfit` | `0` |
| 4 | `profitIfSoldToday` | `-3` |
| 5 | `bestProfit` | `0` |
| 6 | `lowestPrice` | `2` |
| 7 | `profitIfSoldToday` | `4` |
| 8 | `bestProfit` | `4` |
| 9 | `lowestPrice` | `2` |
| 10 | `profitIfSoldToday` | `-1` |
| 11 | `bestProfit` | `4` |
| 12 | `lowestPrice` | `1` |
| 13 | `profitIfSoldToday` | `3` |
| 14 | `bestProfit` | `4` |
| 15 | `lowestPrice` | `1` |

Final result: **`4`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
