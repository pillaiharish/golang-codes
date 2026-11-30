# Q28. 377. Combination Sum IV — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
[]int{1,2},3
```

Expected result: `3`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive(target=3)` | — |
| 2 | `call recurse(a=3)` | — |
| 3 | `call recurse(a=2)` | — |
| 4 | `call recurse(a=1)` | — |
| 5 | `call recurse(a=0)` | — |
| 6 | `return recurse` | `1` |
| 7 | `return recurse` | `1` |
| 8 | `call recurse(a=0)` | — |
| 9 | `return recurse` | `1` |
| 10 | `return recurse` | `2` |
| 11 | `call recurse(a=1)` | — |
| 12 | `call recurse(a=0)` | — |
| 13 | `return recurse` | `1` |
| 14 | `return recurse` | `1` |
| 15 | `return recurse` | `3` |
| 16 | `return solveRecursive` | `3` |

Final result: **`3`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo(target=3)` | — |
| 2 | `call memoHelper(a=3)` | — |
| 3 | `call memoHelper(a=2)` | — |
| 4 | `call memoHelper(a=1)` | — |
| 5 | `call memoHelper(a=0)` | — |
| 6 | `return memoHelper` | `1` |
| 7 | `return memoHelper` | `1` |
| 8 | `call memoHelper(a=0)` | — |
| 9 | `return memoHelper` | `1` |
| 10 | `return memoHelper` | `2` |
| 11 | `call memoHelper(a=1)` | — |
| 12 | `memo hit` | `reuse saved answer` |
| 13 | `return memoHelper` | `1` |
| 14 | `return memoHelper` | `3` |
| 15 | `return solveMemo` | `3` |

Final result: **`3`**.

## Tabulated

Amount is the outer loop. Each final number extends all sequences for its remainder.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0]` | `1` |
| 3 | `dp[1]` | `1` |
| 4 | `dp[2]` | `1` |
| 5 | `dp[2]` | `2` |
| 6 | `dp[3]` | `2` |
| 7 | `dp[3]` | `3` |

Final result: **`3`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
