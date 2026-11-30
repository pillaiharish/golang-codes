# Q50. 188. Best Time to Buy and Sell Stock IV — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
1,[]int{1,4,2,7}
```

Expected result: `6`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive(k=1)` | — |
| 2 | `call tradeRecursive(day=0, action=0, limit=2)` | — |
| 3 | `call tradeRecursive(day=1, action=0, limit=2)` | — |
| 4 | `call tradeRecursive(day=2, action=0, limit=2)` | — |
| 5 | `call tradeRecursive(day=3, action=0, limit=2)` | — |
| 6 | `call tradeRecursive(day=4, action=0, limit=2)` | — |
| 7 | `return tradeRecursive` | `0` |
| 8 | `call tradeRecursive(day=4, action=1, limit=2)` | — |
| 9 | `return tradeRecursive` | `0` |
| 10 | `return tradeRecursive` | `0` |
| 11 | `call tradeRecursive(day=3, action=1, limit=2)` | — |
| 12 | `call tradeRecursive(day=4, action=1, limit=2)` | — |
| 13 | `return tradeRecursive` | `0` |
| 14 | `call tradeRecursive(day=4, action=2, limit=2)` | — |
| 15 | `return tradeRecursive` | `0` |
| 16 | `return tradeRecursive` | `7` |
| 17 | `return tradeRecursive` | `5` |
| 18 | `call tradeRecursive(day=2, action=1, limit=2)` | — |
| 19 | `call tradeRecursive(day=3, action=1, limit=2)` | — |
| 20 | `call tradeRecursive(day=4, action=1, limit=2)` | — |
| 21 | `return tradeRecursive` | `0` |
| 22 | `call tradeRecursive(day=4, action=2, limit=2)` | — |
| 23 | `return tradeRecursive` | `0` |
| 24 | `return tradeRecursive` | `7` |
| 25 | `call tradeRecursive(day=3, action=2, limit=2)` | — |
| 26 | `return tradeRecursive` | `0` |
| 27 | `return tradeRecursive` | `7` |
| 28 | `return tradeRecursive` | `5` |
| 29 | `call tradeRecursive(day=1, action=1, limit=2)` | — |
| 30 | `call tradeRecursive(day=2, action=1, limit=2)` | — |
| 31 | `call tradeRecursive(day=3, action=1, limit=2)` | — |
| 32 | `call tradeRecursive(day=4, action=1, limit=2)` | — |
| 33 | `return tradeRecursive` | `0` |
| 34 | `call tradeRecursive(day=4, action=2, limit=2)` | — |
| 35 | `return tradeRecursive` | `0` |
| 36 | `return tradeRecursive` | `7` |
| 37 | `call tradeRecursive(day=3, action=2, limit=2)` | — |
| 38 | `return tradeRecursive` | `0` |
| 39 | `return tradeRecursive` | `7` |
| 40 | `call tradeRecursive(day=2, action=2, limit=2)` | — |
| 41 | `return tradeRecursive` | `0` |
| 42 | `return tradeRecursive` | `7` |
| 43 | `return tradeRecursive` | `6` |
| 44 | `return solveRecursive` | `6` |

Final result: **`6`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo(k=1)` | — |
| 2 | `call tradeMemo(day=0, action=0, limit=2)` | — |
| 3 | `call tradeMemo(day=1, action=0, limit=2)` | — |
| 4 | `call tradeMemo(day=2, action=0, limit=2)` | — |
| 5 | `call tradeMemo(day=3, action=0, limit=2)` | — |
| 6 | `call tradeMemo(day=4, action=0, limit=2)` | — |
| 7 | `return tradeMemo` | `0` |
| 8 | `call tradeMemo(day=4, action=1, limit=2)` | — |
| 9 | `return tradeMemo` | `0` |
| 10 | `return tradeMemo` | `0` |
| 11 | `call tradeMemo(day=3, action=1, limit=2)` | — |
| 12 | `call tradeMemo(day=4, action=1, limit=2)` | — |
| 13 | `return tradeMemo` | `0` |
| 14 | `call tradeMemo(day=4, action=2, limit=2)` | — |
| 15 | `return tradeMemo` | `0` |
| 16 | `return tradeMemo` | `7` |
| 17 | `return tradeMemo` | `5` |
| 18 | `call tradeMemo(day=2, action=1, limit=2)` | — |
| 19 | `call tradeMemo(day=3, action=1, limit=2)` | — |
| 20 | `memo hit` | `reuse saved answer` |
| 21 | `return tradeMemo` | `7` |
| 22 | `call tradeMemo(day=3, action=2, limit=2)` | — |
| 23 | `return tradeMemo` | `0` |
| 24 | `return tradeMemo` | `7` |
| 25 | `return tradeMemo` | `5` |
| 26 | `call tradeMemo(day=1, action=1, limit=2)` | — |
| 27 | `call tradeMemo(day=2, action=1, limit=2)` | — |
| 28 | `memo hit` | `reuse saved answer` |
| 29 | `return tradeMemo` | `7` |
| 30 | `call tradeMemo(day=2, action=2, limit=2)` | — |
| 31 | `return tradeMemo` | `0` |
| 32 | `return tradeMemo` | `7` |
| 33 | `return tradeMemo` | `6` |
| 34 | `return solveMemo` | `6` |

Final result: **`6`**.

## Tabulated

Fill days backward over 4 actions for two transactions, or 2*K actions for K transactions. Each transition reads the next day.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[3][1]` | `7` |
| 3 | `dp[3][0]` | `0` |
| 4 | `dp[2][1]` | `7` |
| 5 | `dp[2][0]` | `5` |
| 6 | `dp[1][1]` | `7` |
| 7 | `dp[1][0]` | `5` |
| 8 | `dp[0][1]` | `7` |
| 9 | `dp[0][0]` | `6` |

Final result: **`6`**.

## Optimized

K=min(k,floor(n/2)). Empty input and k=0 return zero. At most floor(n/2) profitable completed transactions are needed, so a larger cap permits the unlimited-trading sum of positive adjacent differences. The source caps the state dimension before allocation.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `limit` | `2` |
| 3 | `skip` | `0` |
| 4 | `take` | `7` |
| 5 | `current[1]` | `7` |
| 6 | `skip` | `0` |
| 7 | `take` | `-7` |
| 8 | `current[0]` | `0` |
| 9 | `next` | `[0 7 0]` |
| 10 | `skip` | `7` |
| 11 | `take` | `2` |
| 12 | `current[1]` | `7` |
| 13 | `skip` | `0` |
| 14 | `take` | `5` |
| 15 | `current[0]` | `5` |
| 16 | `next` | `[5 7 0]` |
| 17 | `skip` | `7` |
| 18 | `take` | `4` |
| 19 | `current[1]` | `7` |
| 20 | `skip` | `5` |
| 21 | `take` | `3` |
| 22 | `current[0]` | `5` |
| 23 | `next` | `[5 7 0]` |
| 24 | `skip` | `7` |
| 25 | `take` | `1` |
| 26 | `current[1]` | `7` |
| 27 | `skip` | `5` |
| 28 | `take` | `6` |
| 29 | `current[0]` | `6` |
| 30 | `next` | `[6 7 0]` |

Final result: **`6`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
