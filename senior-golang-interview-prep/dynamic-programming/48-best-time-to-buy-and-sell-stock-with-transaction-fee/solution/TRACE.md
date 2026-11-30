# Q48. 714. Best Time to Buy and Sell Stock with Transaction Fee — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{1,4,2,7},2
```

Expected result: `4`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive(fee=2)` | — |
| 2 | `call tradeRecursive(fee=2, day=0, holding=0)` | — |
| 3 | `call tradeRecursive(fee=2, day=1, holding=0)` | — |
| 4 | `call tradeRecursive(fee=2, day=2, holding=0)` | — |
| 5 | `call tradeRecursive(fee=2, day=3, holding=0)` | — |
| 6 | `call tradeRecursive(fee=2, day=4, holding=0)` | — |
| 7 | `return tradeRecursive` | `0` |
| 8 | `call tradeRecursive(fee=2, day=4, holding=1)` | — |
| 9 | `return tradeRecursive` | `0` |
| 10 | `return tradeRecursive` | `0` |
| 11 | `call tradeRecursive(fee=2, day=3, holding=1)` | — |
| 12 | `call tradeRecursive(fee=2, day=4, holding=1)` | — |
| 13 | `return tradeRecursive` | `0` |
| 14 | `call tradeRecursive(fee=2, day=4, holding=0)` | — |
| 15 | `return tradeRecursive` | `0` |
| 16 | `return tradeRecursive` | `5` |
| 17 | `return tradeRecursive` | `3` |
| 18 | `call tradeRecursive(fee=2, day=2, holding=1)` | — |
| 19 | `call tradeRecursive(fee=2, day=3, holding=1)` | — |
| 20 | `call tradeRecursive(fee=2, day=4, holding=1)` | — |
| 21 | `return tradeRecursive` | `0` |
| 22 | `call tradeRecursive(fee=2, day=4, holding=0)` | — |
| 23 | `return tradeRecursive` | `0` |
| 24 | `return tradeRecursive` | `5` |
| 25 | `call tradeRecursive(fee=2, day=3, holding=0)` | — |
| 26 | `call tradeRecursive(fee=2, day=4, holding=0)` | — |
| 27 | `return tradeRecursive` | `0` |
| 28 | `call tradeRecursive(fee=2, day=4, holding=1)` | — |
| 29 | `return tradeRecursive` | `0` |
| 30 | `return tradeRecursive` | `0` |
| 31 | `return tradeRecursive` | `5` |
| 32 | `return tradeRecursive` | `3` |
| 33 | `call tradeRecursive(fee=2, day=1, holding=1)` | — |
| 34 | `call tradeRecursive(fee=2, day=2, holding=1)` | — |
| 35 | `call tradeRecursive(fee=2, day=3, holding=1)` | — |
| 36 | `call tradeRecursive(fee=2, day=4, holding=1)` | — |
| 37 | `return tradeRecursive` | `0` |
| 38 | `call tradeRecursive(fee=2, day=4, holding=0)` | — |
| 39 | `return tradeRecursive` | `0` |
| 40 | `return tradeRecursive` | `5` |
| 41 | `call tradeRecursive(fee=2, day=3, holding=0)` | — |
| 42 | `call tradeRecursive(fee=2, day=4, holding=0)` | — |
| 43 | `return tradeRecursive` | `0` |
| 44 | `call tradeRecursive(fee=2, day=4, holding=1)` | — |
| 45 | `return tradeRecursive` | `0` |
| 46 | `return tradeRecursive` | `0` |
| 47 | `return tradeRecursive` | `5` |
| 48 | `call tradeRecursive(fee=2, day=2, holding=0)` | — |
| 49 | `call tradeRecursive(fee=2, day=3, holding=0)` | — |
| 50 | `call tradeRecursive(fee=2, day=4, holding=0)` | — |
| 51 | `return tradeRecursive` | `0` |
| 52 | `call tradeRecursive(fee=2, day=4, holding=1)` | — |
| 53 | `return tradeRecursive` | `0` |
| 54 | `return tradeRecursive` | `0` |
| 55 | `call tradeRecursive(fee=2, day=3, holding=1)` | — |
| 56 | `call tradeRecursive(fee=2, day=4, holding=1)` | — |
| 57 | `return tradeRecursive` | `0` |
| 58 | `call tradeRecursive(fee=2, day=4, holding=0)` | — |
| 59 | `return tradeRecursive` | `0` |
| 60 | `return tradeRecursive` | `5` |
| 61 | `return tradeRecursive` | `3` |
| 62 | `return tradeRecursive` | `5` |
| 63 | `return tradeRecursive` | `4` |
| 64 | `return solveRecursive` | `4` |

Final result: **`4`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo(fee=2)` | — |
| 2 | `call tradeMemo(fee=2, day=0, holding=0)` | — |
| 3 | `call tradeMemo(fee=2, day=1, holding=0)` | — |
| 4 | `call tradeMemo(fee=2, day=2, holding=0)` | — |
| 5 | `call tradeMemo(fee=2, day=3, holding=0)` | — |
| 6 | `call tradeMemo(fee=2, day=4, holding=0)` | — |
| 7 | `return tradeMemo` | `0` |
| 8 | `call tradeMemo(fee=2, day=4, holding=1)` | — |
| 9 | `return tradeMemo` | `0` |
| 10 | `return tradeMemo` | `0` |
| 11 | `call tradeMemo(fee=2, day=3, holding=1)` | — |
| 12 | `call tradeMemo(fee=2, day=4, holding=1)` | — |
| 13 | `return tradeMemo` | `0` |
| 14 | `call tradeMemo(fee=2, day=4, holding=0)` | — |
| 15 | `return tradeMemo` | `0` |
| 16 | `return tradeMemo` | `5` |
| 17 | `return tradeMemo` | `3` |
| 18 | `call tradeMemo(fee=2, day=2, holding=1)` | — |
| 19 | `call tradeMemo(fee=2, day=3, holding=1)` | — |
| 20 | `memo hit` | `reuse saved answer` |
| 21 | `return tradeMemo` | `5` |
| 22 | `call tradeMemo(fee=2, day=3, holding=0)` | — |
| 23 | `memo hit` | `reuse saved answer` |
| 24 | `return tradeMemo` | `0` |
| 25 | `return tradeMemo` | `5` |
| 26 | `return tradeMemo` | `3` |
| 27 | `call tradeMemo(fee=2, day=1, holding=1)` | — |
| 28 | `call tradeMemo(fee=2, day=2, holding=1)` | — |
| 29 | `memo hit` | `reuse saved answer` |
| 30 | `return tradeMemo` | `5` |
| 31 | `call tradeMemo(fee=2, day=2, holding=0)` | — |
| 32 | `memo hit` | `reuse saved answer` |
| 33 | `return tradeMemo` | `3` |
| 34 | `return tradeMemo` | `5` |
| 35 | `return tradeMemo` | `4` |
| 36 | `return solveMemo` | `4` |

Final result: **`4`**.

## Tabulated

Fill days backward with two states: 0 means not holding, 1 means holding. Subtract the fee exactly once, at sale.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[3][0]` | `0` |
| 3 | `dp[3][1]` | `5` |
| 4 | `dp[2][0]` | `3` |
| 5 | `dp[2][1]` | `5` |
| 6 | `dp[1][0]` | `3` |
| 7 | `dp[1][1]` | `5` |
| 8 | `dp[0][0]` | `4` |
| 9 | `dp[0][1]` | `5` |

Final result: **`4`**.

## Optimized

Keep nextCash and nextHold, the two answers for the next day. Compute currentCash and currentHold from those old values before shifting them. Return the not-holding state at day 0.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `nextCash` | `0` |
| 3 | `nextHold` | `0` |
| 4 | `buy` | `-7` |
| 5 | `currentCash` | `0` |
| 6 | `sell` | `5` |
| 7 | `currentHold` | `5` |
| 8 | `nextCash` | `0` |
| 9 | `nextHold` | `5` |
| 10 | `buy` | `3` |
| 11 | `currentCash` | `3` |
| 12 | `sell` | `0` |
| 13 | `currentHold` | `5` |
| 14 | `nextCash` | `3` |
| 15 | `nextHold` | `5` |
| 16 | `buy` | `1` |
| 17 | `currentCash` | `3` |
| 18 | `sell` | `5` |
| 19 | `currentHold` | `5` |
| 20 | `nextCash` | `3` |
| 21 | `nextHold` | `5` |
| 22 | `buy` | `4` |
| 23 | `currentCash` | `4` |
| 24 | `sell` | `2` |
| 25 | `currentHold` | `5` |
| 26 | `nextCash` | `4` |
| 27 | `nextHold` | `5` |

Final result: **`4`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
