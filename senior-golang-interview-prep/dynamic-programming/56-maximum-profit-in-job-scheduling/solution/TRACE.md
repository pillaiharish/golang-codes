# Q56. 1235. Maximum Profit in Job Scheduling — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{1,2,3},[]int{2,4,5},[]int{20,50,30}
```

Expected result: `70`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(index=0)` | — |
| 3 | `call recurse(index=1)` | — |
| 4 | `call recurse(index=2)` | — |
| 5 | `call recurse(index=3)` | — |
| 6 | `return recurse` | `0` |
| 7 | `call recurse(index=3)` | — |
| 8 | `return recurse` | `0` |
| 9 | `return recurse` | `30` |
| 10 | `call recurse(index=3)` | — |
| 11 | `return recurse` | `0` |
| 12 | `return recurse` | `50` |
| 13 | `call recurse(index=1)` | — |
| 14 | `call recurse(index=2)` | — |
| 15 | `call recurse(index=3)` | — |
| 16 | `return recurse` | `0` |
| 17 | `call recurse(index=3)` | — |
| 18 | `return recurse` | `0` |
| 19 | `return recurse` | `30` |
| 20 | `call recurse(index=3)` | — |
| 21 | `return recurse` | `0` |
| 22 | `return recurse` | `50` |
| 23 | `return recurse` | `70` |
| 24 | `return solveRecursive` | `70` |

Final result: **`70`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(index=0)` | — |
| 3 | `call memoHelper(index=1)` | — |
| 4 | `call memoHelper(index=2)` | — |
| 5 | `call memoHelper(index=3)` | — |
| 6 | `return memoHelper` | `0` |
| 7 | `call memoHelper(index=3)` | — |
| 8 | `return memoHelper` | `0` |
| 9 | `return memoHelper` | `30` |
| 10 | `call memoHelper(index=3)` | — |
| 11 | `return memoHelper` | `0` |
| 12 | `return memoHelper` | `50` |
| 13 | `call memoHelper(index=1)` | — |
| 14 | `memo hit` | `reuse saved answer` |
| 15 | `return memoHelper` | `50` |
| 16 | `return memoHelper` | `70` |
| 17 | `return solveMemo` | `70` |

Final result: **`70`**.

## Tabulated

Sort by start time, precompute the next compatible job with binary search, and fill from right to left.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[2]` | `30` |
| 3 | `dp[1]` | `50` |
| 4 | `dp[0]` | `70` |

Final result: **`70`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
