# Q47. 309. Best Time to Buy and Sell Stock with Cooldown — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{1,2,3,0,2}
```

Expected result: `3`.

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
| 15 | `call tradeRecursive(day=6, holding=0)` | — |
| 16 | `return tradeRecursive` | `0` |
| 17 | `return tradeRecursive` | `2` |
| 18 | `return tradeRecursive` | `2` |
| 19 | `call tradeRecursive(day=3, holding=1)` | — |
| 20 | `call tradeRecursive(day=4, holding=1)` | — |
| 21 | `call tradeRecursive(day=5, holding=1)` | — |
| 22 | `return tradeRecursive` | `0` |
| 23 | `call tradeRecursive(day=6, holding=0)` | — |
| 24 | `return tradeRecursive` | `0` |
| 25 | `return tradeRecursive` | `2` |
| 26 | `call tradeRecursive(day=5, holding=0)` | — |
| 27 | `return tradeRecursive` | `0` |
| 28 | `return tradeRecursive` | `2` |
| 29 | `return tradeRecursive` | `2` |
| 30 | `call tradeRecursive(day=2, holding=1)` | — |
| 31 | `call tradeRecursive(day=3, holding=1)` | — |
| 32 | `call tradeRecursive(day=4, holding=1)` | — |
| 33 | `call tradeRecursive(day=5, holding=1)` | — |
| 34 | `return tradeRecursive` | `0` |
| 35 | `call tradeRecursive(day=6, holding=0)` | — |
| 36 | `return tradeRecursive` | `0` |
| 37 | `return tradeRecursive` | `2` |
| 38 | `call tradeRecursive(day=5, holding=0)` | — |
| 39 | `return tradeRecursive` | `0` |
| 40 | `return tradeRecursive` | `2` |
| 41 | `call tradeRecursive(day=4, holding=0)` | — |
| 42 | `call tradeRecursive(day=5, holding=0)` | — |
| 43 | `return tradeRecursive` | `0` |
| 44 | `call tradeRecursive(day=5, holding=1)` | — |
| 45 | `return tradeRecursive` | `0` |
| 46 | `return tradeRecursive` | `0` |
| 47 | `return tradeRecursive` | `3` |
| 48 | `return tradeRecursive` | `2` |
| 49 | `call tradeRecursive(day=1, holding=1)` | — |
| 50 | `call tradeRecursive(day=2, holding=1)` | — |
| 51 | `call tradeRecursive(day=3, holding=1)` | — |
| 52 | `call tradeRecursive(day=4, holding=1)` | — |
| 53 | `call tradeRecursive(day=5, holding=1)` | — |
| 54 | `return tradeRecursive` | `0` |
| 55 | `call tradeRecursive(day=6, holding=0)` | — |
| 56 | `return tradeRecursive` | `0` |
| 57 | `return tradeRecursive` | `2` |
| 58 | `call tradeRecursive(day=5, holding=0)` | — |
| 59 | `return tradeRecursive` | `0` |
| 60 | `return tradeRecursive` | `2` |
| 61 | `call tradeRecursive(day=4, holding=0)` | — |
| 62 | `call tradeRecursive(day=5, holding=0)` | — |
| 63 | `return tradeRecursive` | `0` |
| 64 | `call tradeRecursive(day=5, holding=1)` | — |
| 65 | `return tradeRecursive` | `0` |
| 66 | `return tradeRecursive` | `0` |
| 67 | `return tradeRecursive` | `3` |
| 68 | `call tradeRecursive(day=3, holding=0)` | — |
| 69 | `call tradeRecursive(day=4, holding=0)` | — |
| 70 | `call tradeRecursive(day=5, holding=0)` | — |
| 71 | `return tradeRecursive` | `0` |
| 72 | `call tradeRecursive(day=5, holding=1)` | — |
| 73 | `return tradeRecursive` | `0` |
| 74 | `return tradeRecursive` | `0` |
| 75 | `call tradeRecursive(day=4, holding=1)` | — |
| 76 | `call tradeRecursive(day=5, holding=1)` | — |
| 77 | `return tradeRecursive` | `0` |
| 78 | `call tradeRecursive(day=6, holding=0)` | — |
| 79 | `return tradeRecursive` | `0` |
| 80 | `return tradeRecursive` | `2` |

Showing the first 80 records; 4 later records are omitted to keep this trace readable. Continue the same steps to reach the final result below.

Final result: **`3`**.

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
| 15 | `call tradeMemo(day=6, holding=0)` | — |
| 16 | `return tradeMemo` | `0` |
| 17 | `return tradeMemo` | `2` |
| 18 | `return tradeMemo` | `2` |
| 19 | `call tradeMemo(day=3, holding=1)` | — |
| 20 | `call tradeMemo(day=4, holding=1)` | — |
| 21 | `memo hit` | `reuse saved answer` |
| 22 | `return tradeMemo` | `2` |
| 23 | `call tradeMemo(day=5, holding=0)` | — |
| 24 | `return tradeMemo` | `0` |
| 25 | `return tradeMemo` | `2` |
| 26 | `return tradeMemo` | `2` |
| 27 | `call tradeMemo(day=2, holding=1)` | — |
| 28 | `call tradeMemo(day=3, holding=1)` | — |
| 29 | `memo hit` | `reuse saved answer` |
| 30 | `return tradeMemo` | `2` |
| 31 | `call tradeMemo(day=4, holding=0)` | — |
| 32 | `memo hit` | `reuse saved answer` |
| 33 | `return tradeMemo` | `0` |
| 34 | `return tradeMemo` | `3` |
| 35 | `return tradeMemo` | `2` |
| 36 | `call tradeMemo(day=1, holding=1)` | — |
| 37 | `call tradeMemo(day=2, holding=1)` | — |
| 38 | `memo hit` | `reuse saved answer` |
| 39 | `return tradeMemo` | `3` |
| 40 | `call tradeMemo(day=3, holding=0)` | — |
| 41 | `memo hit` | `reuse saved answer` |
| 42 | `return tradeMemo` | `2` |
| 43 | `return tradeMemo` | `4` |
| 44 | `return tradeMemo` | `3` |
| 45 | `return solveMemo` | `3` |

Final result: **`3`**.

## Tabulated

Fill days backward with two states: 0 means not holding, 1 means holding. Selling jumps two days to enforce the cooldown.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[4][0]` | `0` |
| 3 | `dp[4][1]` | `2` |
| 4 | `dp[3][0]` | `2` |
| 5 | `dp[3][1]` | `2` |
| 6 | `dp[2][0]` | `2` |
| 7 | `dp[2][1]` | `3` |
| 8 | `dp[1][0]` | `2` |
| 9 | `dp[1][1]` | `4` |
| 10 | `dp[0][0]` | `3` |
| 11 | `dp[0][1]` | `4` |

Final result: **`3`**.

## Optimized

Keep nextCash, nextHold, and cashAfterCooldown. Selling uses cashAfterCooldown; buying and skipping use the next-day states. Shift only after computing both current states.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `nextCash` | `0` |
| 3 | `nextHold` | `0` |
| 4 | `cashAfterCooldown` | `0` |
| 5 | `buy` | `-2` |
| 6 | `currentCash` | `0` |
| 7 | `sell` | `2` |
| 8 | `currentHold` | `2` |
| 9 | `cashAfterCooldown` | `0` |
| 10 | `nextCash` | `0` |
| 11 | `nextHold` | `2` |
| 12 | `buy` | `2` |
| 13 | `currentCash` | `2` |
| 14 | `sell` | `0` |
| 15 | `currentHold` | `2` |
| 16 | `cashAfterCooldown` | `0` |
| 17 | `nextCash` | `2` |
| 18 | `nextHold` | `2` |
| 19 | `buy` | `-1` |
| 20 | `currentCash` | `2` |
| 21 | `sell` | `3` |
| 22 | `currentHold` | `3` |
| 23 | `cashAfterCooldown` | `2` |
| 24 | `nextCash` | `2` |
| 25 | `nextHold` | `3` |
| 26 | `buy` | `1` |
| 27 | `currentCash` | `2` |
| 28 | `sell` | `4` |
| 29 | `currentHold` | `4` |
| 30 | `cashAfterCooldown` | `2` |
| 31 | `nextCash` | `2` |
| 32 | `nextHold` | `4` |
| 33 | `buy` | `3` |
| 34 | `currentCash` | `3` |
| 35 | `sell` | `3` |
| 36 | `currentHold` | `4` |
| 37 | `cashAfterCooldown` | `2` |
| 38 | `nextCash` | `3` |
| 39 | `nextHold` | `4` |

Final result: **`3`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
