# Q33. 673. Number of Longest Increasing Subsequence — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{1,3,2,4}
```

Expected result: `2`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(index=0)` | — |
| 3 | `return recurse` | `length=1 count=1` |
| 4 | `call recurse(index=1)` | — |
| 5 | `call recurse(index=0)` | — |
| 6 | `return recurse` | `length=1 count=1` |
| 7 | `return recurse` | `length=2 count=1` |
| 8 | `call recurse(index=2)` | — |
| 9 | `call recurse(index=0)` | — |
| 10 | `return recurse` | `length=1 count=1` |
| 11 | `return recurse` | `length=2 count=1` |
| 12 | `call recurse(index=3)` | — |
| 13 | `call recurse(index=0)` | — |
| 14 | `return recurse` | `length=1 count=1` |
| 15 | `call recurse(index=1)` | — |
| 16 | `call recurse(index=0)` | — |
| 17 | `return recurse` | `length=1 count=1` |
| 18 | `return recurse` | `length=2 count=1` |
| 19 | `call recurse(index=2)` | — |
| 20 | `call recurse(index=0)` | — |
| 21 | `return recurse` | `length=1 count=1` |
| 22 | `return recurse` | `length=2 count=1` |
| 23 | `return recurse` | `length=3 count=2` |
| 24 | `return solveRecursive` | `2` |

Final result: **`2`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(index=0)` | — |
| 3 | `return memoHelper` | `length=1 count=1` |
| 4 | `call memoHelper(index=1)` | — |
| 5 | `call memoHelper(index=0)` | — |
| 6 | `memo hit` | `reuse saved answer` |
| 7 | `return memoHelper` | `length=1 count=1` |
| 8 | `return memoHelper` | `length=2 count=1` |
| 9 | `call memoHelper(index=2)` | — |
| 10 | `call memoHelper(index=0)` | — |
| 11 | `memo hit` | `reuse saved answer` |
| 12 | `return memoHelper` | `length=1 count=1` |
| 13 | `return memoHelper` | `length=2 count=1` |
| 14 | `call memoHelper(index=3)` | — |
| 15 | `call memoHelper(index=0)` | — |
| 16 | `memo hit` | `reuse saved answer` |
| 17 | `return memoHelper` | `length=1 count=1` |
| 18 | `call memoHelper(index=1)` | — |
| 19 | `memo hit` | `reuse saved answer` |
| 20 | `return memoHelper` | `length=2 count=1` |
| 21 | `call memoHelper(index=2)` | — |
| 22 | `memo hit` | `reuse saved answer` |
| 23 | `return memoHelper` | `length=2 count=1` |
| 24 | `return memoHelper` | `length=3 count=2` |
| 25 | `return solveMemo` | `2` |

Final result: **`2`**.

## Tabulated

Keep a length/count pair per endpoint, then add counts only at the global maximum length.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0]` | `length=1 count=1` |
| 3 | `dp[1]` | `length=1 count=1` |
| 4 | `dp[1].length` | `2` |
| 5 | `dp[1].count` | `1` |
| 6 | `dp[2]` | `length=1 count=1` |
| 7 | `dp[2].length` | `2` |
| 8 | `dp[2].count` | `1` |
| 9 | `dp[3]` | `length=1 count=1` |
| 10 | `dp[3].length` | `2` |
| 11 | `dp[3].count` | `1` |
| 12 | `dp[3].length` | `3` |
| 13 | `dp[3].count` | `1` |
| 14 | `dp[3].count` | `2` |

Final result: **`2`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
