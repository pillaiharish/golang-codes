# Q13. 53. Maximum Subarray — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{-4,-2,-7}
```

Expected result: `-2`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(index=0)` | — |
| 3 | `return recurse` | `-4` |
| 4 | `call recurse(index=1)` | — |
| 5 | `call recurse(index=0)` | — |
| 6 | `return recurse` | `-4` |
| 7 | `return recurse` | `-2` |
| 8 | `call recurse(index=2)` | — |
| 9 | `call recurse(index=1)` | — |
| 10 | `call recurse(index=0)` | — |
| 11 | `return recurse` | `-4` |
| 12 | `return recurse` | `-2` |
| 13 | `return recurse` | `-7` |
| 14 | `return solveRecursive` | `-2` |

Final result: **`-2`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(index=0)` | — |
| 3 | `return memoHelper` | `-4` |
| 4 | `call memoHelper(index=1)` | — |
| 5 | `call memoHelper(index=0)` | — |
| 6 | `return memoHelper` | `-4` |
| 7 | `return memoHelper` | `-2` |
| 8 | `call memoHelper(index=2)` | — |
| 9 | `call memoHelper(index=1)` | — |
| 10 | `memo hit` | `reuse saved answer` |
| 11 | `return memoHelper` | `-2` |
| 12 | `return memoHelper` | `-7` |
| 13 | `return solveMemo` | `-2` |

Final result: **`-2`**.

## Tabulated

Fill endpoints from left to right, keeping a separate maximum across endpoints.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0]` | `-4` |
| 3 | `dp[1]` | `-2` |
| 4 | `dp[2]` | `-7` |

Final result: **`-2`**.

## Optimized

Kadane’s algorithm is the rolling-state form. The input must be nonempty, as required by the problem.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `ending` | `-4` |
| 3 | `best` | `-4` |
| 4 | `ending` | `-2` |
| 5 | `best` | `-2` |
| 6 | `ending` | `-7` |
| 7 | `best` | `-2` |

Final result: **`-2`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
