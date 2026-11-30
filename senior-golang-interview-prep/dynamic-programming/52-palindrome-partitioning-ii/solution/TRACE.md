# Q52. 132. Palindrome Partitioning II — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
"aab"
```

Expected result: `1`.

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
| 7 | `return recurse` | `1` |
| 8 | `return recurse` | `2` |
| 9 | `call recurse(index=2)` | — |
| 10 | `call recurse(index=3)` | — |
| 11 | `return recurse` | `0` |
| 12 | `return recurse` | `1` |
| 13 | `return recurse` | `2` |
| 14 | `return solveRecursive` | `1` |

Final result: **`1`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(index=0)` | — |
| 3 | `call memoHelper(index=1)` | — |
| 4 | `call memoHelper(index=2)` | — |
| 5 | `call memoHelper(index=3)` | — |
| 6 | `return memoHelper` | `0` |
| 7 | `return memoHelper` | `1` |
| 8 | `return memoHelper` | `2` |
| 9 | `call memoHelper(index=2)` | — |
| 10 | `memo hit` | `reuse saved answer` |
| 11 | `return memoHelper` | `1` |
| 12 | `return memoHelper` | `2` |
| 13 | `return solveMemo` | `1` |

Final result: **`1`**.

## Tabulated

Build suffix answers backward using a precomputed palindrome table. For nonempty input, cuts=pieces-1.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[1]` | `1` |
| 3 | `dp[1]` | `1` |
| 4 | `dp[2]` | `2` |
| 5 | `dp[2]` | `1` |
| 6 | `dp[2]` | `1` |
| 7 | `dp[3]` | `3` |
| 8 | `dp[3]` | `2` |

Final result: **`1`**.

## Optimized

The recursive baseline enumerates partitions but uses a precomputed palindrome predicate. In the center-based version cuts[0]=-1 makes a palindrome starting at zero need no cut. Empty input returns zero as a supported extension.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `cuts[0]` | `-1` |
| 3 | `cuts[1]` | `0` |
| 4 | `cuts[2]` | `1` |
| 5 | `cuts[3]` | `2` |
| 6 | `expand` | `center-expansion function defined` |
| 7 | `cuts[1]` | `0` |
| 8 | `cuts[2]` | `0` |
| 9 | `cuts[2]` | `0` |
| 10 | `cuts[3]` | `1` |

Final result: **`1`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
