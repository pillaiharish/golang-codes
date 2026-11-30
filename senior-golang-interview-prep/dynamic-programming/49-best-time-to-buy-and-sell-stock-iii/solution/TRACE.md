# Q49. 123. Best Time to Buy and Sell Stock III — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{1,4,2,7}
```

Expected result: `8`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call tradeRecursive(day=0, action=0, limit=4)` | — |
| 3 | `call tradeRecursive(day=1, action=0, limit=4)` | — |
| 4 | `call tradeRecursive(day=2, action=0, limit=4)` | — |
| 5 | `call tradeRecursive(day=3, action=0, limit=4)` | — |
| 6 | `call tradeRecursive(day=4, action=0, limit=4)` | — |
| 7 | `return tradeRecursive` | `0` |
| 8 | `call tradeRecursive(day=4, action=1, limit=4)` | — |
| 9 | `return tradeRecursive` | `0` |
| 10 | `return tradeRecursive` | `0` |
| 11 | `call tradeRecursive(day=3, action=1, limit=4)` | — |
| 12 | `call tradeRecursive(day=4, action=1, limit=4)` | — |
| 13 | `return tradeRecursive` | `0` |
| 14 | `call tradeRecursive(day=4, action=2, limit=4)` | — |
| 15 | `return tradeRecursive` | `0` |
| 16 | `return tradeRecursive` | `7` |
| 17 | `return tradeRecursive` | `5` |
| 18 | `call tradeRecursive(day=2, action=1, limit=4)` | — |
| 19 | `call tradeRecursive(day=3, action=1, limit=4)` | — |
| 20 | `call tradeRecursive(day=4, action=1, limit=4)` | — |
| 21 | `return tradeRecursive` | `0` |
| 22 | `call tradeRecursive(day=4, action=2, limit=4)` | — |
| 23 | `return tradeRecursive` | `0` |
| 24 | `return tradeRecursive` | `7` |
| 25 | `call tradeRecursive(day=3, action=2, limit=4)` | — |
| 26 | `call tradeRecursive(day=4, action=2, limit=4)` | — |
| 27 | `return tradeRecursive` | `0` |
| 28 | `call tradeRecursive(day=4, action=3, limit=4)` | — |
| 29 | `return tradeRecursive` | `0` |
| 30 | `return tradeRecursive` | `0` |
| 31 | `return tradeRecursive` | `7` |
| 32 | `return tradeRecursive` | `5` |
| 33 | `call tradeRecursive(day=1, action=1, limit=4)` | — |
| 34 | `call tradeRecursive(day=2, action=1, limit=4)` | — |
| 35 | `call tradeRecursive(day=3, action=1, limit=4)` | — |
| 36 | `call tradeRecursive(day=4, action=1, limit=4)` | — |
| 37 | `return tradeRecursive` | `0` |
| 38 | `call tradeRecursive(day=4, action=2, limit=4)` | — |
| 39 | `return tradeRecursive` | `0` |
| 40 | `return tradeRecursive` | `7` |
| 41 | `call tradeRecursive(day=3, action=2, limit=4)` | — |
| 42 | `call tradeRecursive(day=4, action=2, limit=4)` | — |
| 43 | `return tradeRecursive` | `0` |
| 44 | `call tradeRecursive(day=4, action=3, limit=4)` | — |
| 45 | `return tradeRecursive` | `0` |
| 46 | `return tradeRecursive` | `0` |
| 47 | `return tradeRecursive` | `7` |
| 48 | `call tradeRecursive(day=2, action=2, limit=4)` | — |
| 49 | `call tradeRecursive(day=3, action=2, limit=4)` | — |
| 50 | `call tradeRecursive(day=4, action=2, limit=4)` | — |
| 51 | `return tradeRecursive` | `0` |
| 52 | `call tradeRecursive(day=4, action=3, limit=4)` | — |
| 53 | `return tradeRecursive` | `0` |
| 54 | `return tradeRecursive` | `0` |
| 55 | `call tradeRecursive(day=3, action=3, limit=4)` | — |
| 56 | `call tradeRecursive(day=4, action=3, limit=4)` | — |
| 57 | `return tradeRecursive` | `0` |
| 58 | `call tradeRecursive(day=4, action=4, limit=4)` | — |
| 59 | `return tradeRecursive` | `0` |
| 60 | `return tradeRecursive` | `7` |
| 61 | `return tradeRecursive` | `5` |
| 62 | `return tradeRecursive` | `9` |
| 63 | `return tradeRecursive` | `8` |
| 64 | `return solveRecursive` | `8` |

Final result: **`8`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call tradeMemo(day=0, action=0, limit=4)` | — |
| 3 | `call tradeMemo(day=1, action=0, limit=4)` | — |
| 4 | `call tradeMemo(day=2, action=0, limit=4)` | — |
| 5 | `call tradeMemo(day=3, action=0, limit=4)` | — |
| 6 | `call tradeMemo(day=4, action=0, limit=4)` | — |
| 7 | `return tradeMemo` | `0` |
| 8 | `call tradeMemo(day=4, action=1, limit=4)` | — |
| 9 | `return tradeMemo` | `0` |
| 10 | `return tradeMemo` | `0` |
| 11 | `call tradeMemo(day=3, action=1, limit=4)` | — |
| 12 | `call tradeMemo(day=4, action=1, limit=4)` | — |
| 13 | `return tradeMemo` | `0` |
| 14 | `call tradeMemo(day=4, action=2, limit=4)` | — |
| 15 | `return tradeMemo` | `0` |
| 16 | `return tradeMemo` | `7` |
| 17 | `return tradeMemo` | `5` |
| 18 | `call tradeMemo(day=2, action=1, limit=4)` | — |
| 19 | `call tradeMemo(day=3, action=1, limit=4)` | — |
| 20 | `memo hit` | `reuse saved answer` |
| 21 | `return tradeMemo` | `7` |
| 22 | `call tradeMemo(day=3, action=2, limit=4)` | — |
| 23 | `call tradeMemo(day=4, action=2, limit=4)` | — |
| 24 | `return tradeMemo` | `0` |
| 25 | `call tradeMemo(day=4, action=3, limit=4)` | — |
| 26 | `return tradeMemo` | `0` |
| 27 | `return tradeMemo` | `0` |
| 28 | `return tradeMemo` | `7` |
| 29 | `return tradeMemo` | `5` |
| 30 | `call tradeMemo(day=1, action=1, limit=4)` | — |
| 31 | `call tradeMemo(day=2, action=1, limit=4)` | — |
| 32 | `memo hit` | `reuse saved answer` |
| 33 | `return tradeMemo` | `7` |
| 34 | `call tradeMemo(day=2, action=2, limit=4)` | — |
| 35 | `call tradeMemo(day=3, action=2, limit=4)` | — |
| 36 | `memo hit` | `reuse saved answer` |
| 37 | `return tradeMemo` | `0` |
| 38 | `call tradeMemo(day=3, action=3, limit=4)` | — |
| 39 | `call tradeMemo(day=4, action=3, limit=4)` | — |
| 40 | `return tradeMemo` | `0` |
| 41 | `call tradeMemo(day=4, action=4, limit=4)` | — |
| 42 | `return tradeMemo` | `0` |
| 43 | `return tradeMemo` | `7` |
| 44 | `return tradeMemo` | `5` |
| 45 | `return tradeMemo` | `9` |
| 46 | `return tradeMemo` | `8` |
| 47 | `return solveMemo` | `8` |

Final result: **`8`**.

## Tabulated

Fill days backward over 4 actions for two transactions, or 2*K actions for K transactions. Each transition reads the next day.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[3][3]` | `7` |
| 3 | `dp[3][2]` | `0` |
| 4 | `dp[3][1]` | `7` |
| 5 | `dp[3][0]` | `0` |
| 6 | `dp[2][3]` | `7` |
| 7 | `dp[2][2]` | `5` |
| 8 | `dp[2][1]` | `7` |
| 9 | `dp[2][0]` | `5` |
| 10 | `dp[1][3]` | `7` |
| 11 | `dp[1][2]` | `5` |
| 12 | `dp[1][1]` | `9` |
| 13 | `dp[1][0]` | `5` |
| 14 | `dp[0][3]` | `7` |
| 15 | `dp[0][2]` | `6` |
| 16 | `dp[0][1]` | `9` |
| 17 | `dp[0][0]` | `8` |

Final result: **`8`**.

## Optimized

Four actions are a fixed-size state set: buy, sell, buy, sell. Keep a next-day row and a current-day row; neither is updated while the other is being read.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `limit` | `4` |
| 3 | `skip` | `0` |
| 4 | `take` | `7` |
| 5 | `current[3]` | `7` |
| 6 | `skip` | `0` |
| 7 | `take` | `-7` |
| 8 | `current[2]` | `0` |
| 9 | `skip` | `0` |
| 10 | `take` | `7` |
| 11 | `current[1]` | `7` |
| 12 | `skip` | `0` |
| 13 | `take` | `-7` |
| 14 | `current[0]` | `0` |
| 15 | `next` | `[0 7 0 7 0]` |
| 16 | `skip` | `7` |
| 17 | `take` | `2` |
| 18 | `current[3]` | `7` |
| 19 | `skip` | `0` |
| 20 | `take` | `5` |
| 21 | `current[2]` | `5` |
| 22 | `skip` | `7` |
| 23 | `take` | `2` |
| 24 | `current[1]` | `7` |
| 25 | `skip` | `0` |
| 26 | `take` | `5` |
| 27 | `current[0]` | `5` |
| 28 | `next` | `[5 7 5 7 0]` |
| 29 | `skip` | `7` |
| 30 | `take` | `4` |
| 31 | `current[3]` | `7` |
| 32 | `skip` | `5` |
| 33 | `take` | `3` |
| 34 | `current[2]` | `5` |
| 35 | `skip` | `7` |
| 36 | `take` | `9` |
| 37 | `current[1]` | `9` |
| 38 | `skip` | `5` |
| 39 | `take` | `3` |
| 40 | `current[0]` | `5` |
| 41 | `next` | `[5 9 5 7 0]` |
| 42 | `skip` | `7` |
| 43 | `take` | `1` |
| 44 | `current[3]` | `7` |
| 45 | `skip` | `5` |
| 46 | `take` | `6` |
| 47 | `current[2]` | `6` |
| 48 | `skip` | `9` |
| 49 | `take` | `6` |
| 50 | `current[1]` | `9` |
| 51 | `skip` | `5` |
| 52 | `take` | `8` |
| 53 | `current[0]` | `8` |
| 54 | `next` | `[8 9 6 7 0]` |

Final result: **`8`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
