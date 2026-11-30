# Q39. 647. Palindromic Substrings — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
"aaa"
```

Expected result: `6`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(left=0, right=0)` | — |
| 3 | `return recurse` | `true` |
| 4 | `call recurse(left=0, right=1)` | — |
| 5 | `call recurse(left=1, right=0)` | — |
| 6 | `return recurse` | `true` |
| 7 | `return recurse` | `true` |
| 8 | `call recurse(left=0, right=2)` | — |
| 9 | `call recurse(left=1, right=1)` | — |
| 10 | `return recurse` | `true` |
| 11 | `return recurse` | `true` |
| 12 | `call recurse(left=1, right=1)` | — |
| 13 | `return recurse` | `true` |
| 14 | `call recurse(left=1, right=2)` | — |
| 15 | `call recurse(left=2, right=1)` | — |
| 16 | `return recurse` | `true` |
| 17 | `return recurse` | `true` |
| 18 | `call recurse(left=2, right=2)` | — |
| 19 | `return recurse` | `true` |
| 20 | `return solveRecursive` | `6` |

Final result: **`6`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(left=0, right=0)` | — |
| 3 | `return memoHelper` | `true` |
| 4 | `call memoHelper(left=0, right=1)` | — |
| 5 | `call memoHelper(left=1, right=0)` | — |
| 6 | `return memoHelper` | `true` |
| 7 | `return memoHelper` | `true` |
| 8 | `call memoHelper(left=0, right=2)` | — |
| 9 | `call memoHelper(left=1, right=1)` | — |
| 10 | `return memoHelper` | `true` |
| 11 | `return memoHelper` | `true` |
| 12 | `call memoHelper(left=1, right=1)` | — |
| 13 | `return memoHelper` | `true` |
| 14 | `call memoHelper(left=1, right=2)` | — |
| 15 | `call memoHelper(left=2, right=1)` | — |
| 16 | `return memoHelper` | `true` |
| 17 | `return memoHelper` | `true` |
| 18 | `call memoHelper(left=2, right=2)` | — |
| 19 | `return memoHelper` | `true` |
| 20 | `return solveMemo` | `6` |

Final result: **`6`**.

## Tabulated

Fill shorter lengths first and count every valid nonempty interval.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0][0]` | `true` |
| 3 | `dp[1][1]` | `true` |
| 4 | `dp[2][2]` | `true` |
| 5 | `dp[0][1]` | `true` |
| 6 | `dp[1][2]` | `true` |
| 7 | `dp[0][2]` | `true` |

Final result: **`6`**.

## Optimized

Expansion removes the DP table entirely. Both odd and even centers are required. These implementations use ASCII byte positions; convert to runes consistently for code-point semantics. The empty string is supported as an extension.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `count` | `0` |
| 3 | `expand` | `center-expansion function defined` |

Final result: **`6`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
