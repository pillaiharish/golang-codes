# Q38. 5. Longest Palindromic Substring — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
"cbbd"
```

Expected result: `bb`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(left=0, right=0)` | — |
| 3 | `return recurse` | `true` |
| 4 | `call recurse(left=0, right=1)` | — |
| 5 | `return recurse` | `false` |
| 6 | `call recurse(left=0, right=2)` | — |
| 7 | `return recurse` | `false` |
| 8 | `call recurse(left=0, right=3)` | — |
| 9 | `return recurse` | `false` |
| 10 | `call recurse(left=1, right=2)` | — |
| 11 | `call recurse(left=2, right=1)` | — |
| 12 | `return recurse` | `true` |
| 13 | `return recurse` | `true` |
| 14 | `call recurse(left=1, right=3)` | — |
| 15 | `return recurse` | `false` |
| 16 | `return solveRecursive` | `bb` |

Final result: **`bb`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(left=0, right=0)` | — |
| 3 | `return memoHelper` | `true` |
| 4 | `call memoHelper(left=0, right=1)` | — |
| 5 | `return memoHelper` | `false` |
| 6 | `call memoHelper(left=0, right=2)` | — |
| 7 | `return memoHelper` | `false` |
| 8 | `call memoHelper(left=0, right=3)` | — |
| 9 | `return memoHelper` | `false` |
| 10 | `call memoHelper(left=1, right=2)` | — |
| 11 | `call memoHelper(left=2, right=1)` | — |
| 12 | `return memoHelper` | `true` |
| 13 | `return memoHelper` | `true` |
| 14 | `call memoHelper(left=1, right=3)` | — |
| 15 | `return memoHelper` | `false` |
| 16 | `return solveMemo` | `bb` |

Final result: **`bb`**.

## Tabulated

Fill shorter substrings first. Remember the longest valid interval.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0][0]` | `true` |
| 3 | `dp[1][1]` | `true` |
| 4 | `dp[2][2]` | `true` |
| 5 | `dp[3][3]` | `true` |
| 6 | `dp[0][1]` | `false` |
| 7 | `dp[1][2]` | `true` |
| 8 | `dp[2][3]` | `false` |
| 9 | `dp[0][2]` | `false` |
| 10 | `dp[1][3]` | `false` |
| 11 | `dp[0][3]` | `false` |

Final result: **`bb`**.

## Optimized

Expansion removes the DP table entirely. Both odd and even centers are required. These implementations use ASCII byte positions; convert to runes consistently for code-point semantics. The empty string is supported as an extension.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `start` | `0` |
| 3 | `size` | `0` |
| 4 | `expand` | `center-expansion function defined` |
| 5 | `start` | `0` |
| 6 | `size` | `1` |
| 7 | `start` | `1` |
| 8 | `size` | `2` |

Final result: **`bb`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
