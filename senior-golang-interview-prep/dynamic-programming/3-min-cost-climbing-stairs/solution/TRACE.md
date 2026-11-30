# Q3. 746. Min Cost Climbing Stairs — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{4,7,2}
```

Expected result: `6`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call climbRecursive(step=3)` | — |
| 3 | `call climbRecursive(step=2)` | — |
| 4 | `call climbRecursive(step=1)` | — |
| 5 | `return climbRecursive` | `0` |
| 6 | `call climbRecursive(step=0)` | — |
| 7 | `return climbRecursive` | `0` |
| 8 | `return climbRecursive` | `4` |
| 9 | `call climbRecursive(step=1)` | — |
| 10 | `return climbRecursive` | `0` |
| 11 | `return climbRecursive` | `6` |
| 12 | `return solveRecursive` | `6` |

Final result: **`6`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call climbMemoHelper(step=3)` | — |
| 3 | `call climbMemoHelper(step=2)` | — |
| 4 | `call climbMemoHelper(step=1)` | — |
| 5 | `return climbMemoHelper` | `0` |
| 6 | `call climbMemoHelper(step=0)` | — |
| 7 | `return climbMemoHelper` | `0` |
| 8 | `return climbMemoHelper` | `4` |
| 9 | `call climbMemoHelper(step=1)` | — |
| 10 | `return climbMemoHelper` | `0` |
| 11 | `return climbMemoHelper` | `6` |
| 12 | `return solveMemo` | `6` |

Final result: **`6`**.

## Tabulated

Fill step 2 through len(cost); the final position is above the last paid step.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0]` | `0` |
| 3 | `dp[1]` | `0` |
| 4 | `dp[2]` | `4` |
| 5 | `dp[3]` | `6` |

Final result: **`6`**.

## Optimized

Keep the best costs for the previous two positions. Compute the current minimum before moving prev2 and prev1 forward; the input is unchanged.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `prev2` | `0` |
| 3 | `prev1` | `0` |
| 4 | `fromPrevious` | `7` |
| 5 | `fromTwoBack` | `4` |
| 6 | `current` | `4` |
| 7 | `prev2` | `0` |
| 8 | `prev1` | `4` |
| 9 | `fromPrevious` | `6` |
| 10 | `fromTwoBack` | `7` |
| 11 | `current` | `6` |
| 12 | `prev2` | `4` |
| 13 | `prev1` | `6` |

Final result: **`6`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
