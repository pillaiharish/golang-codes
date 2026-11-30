# Q31. 139. Word Break — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
"gogo",[]string{"go"}
```

Expected result: `true`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call recurse(index=0)` | — |
| 3 | `call recurse(index=2)` | — |
| 4 | `call recurse(index=4)` | — |
| 5 | `return recurse` | `true` |
| 6 | `return recurse` | `true` |
| 7 | `return recurse` | `true` |
| 8 | `return solveRecursive` | `true` |

Final result: **`true`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call memoHelper(index=0)` | — |
| 3 | `call memoHelper(index=2)` | — |
| 4 | `call memoHelper(index=4)` | — |
| 5 | `return memoHelper` | `true` |
| 6 | `return memoHelper` | `true` |
| 7 | `return memoHelper` | `true` |
| 8 | `return solveMemo` | `true` |

Final result: **`true`**.

## Tabulated

The table instead marks valid prefixes: a prefix succeeds when it follows a valid prefix with one dictionary word.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveTabulated` |
| 2 | `dp[0]` | `true` |
| 3 | `dp[2]` | `true` |
| 4 | `dp[4]` | `true` |

Final result: **`true`**.

## Optimized

L is the maximum word length capped by n; dictionary construction adds its total character cost. Go substrings do not copy bytes, but map lookup hashes their contents. The optimized variant reduces candidate lengths, not DP storage.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `dict` | `map[go:true]` |
| 3 | `limit` | `0` |
| 4 | `limit` | `2` |
| 5 | `dp[0]` | `true` |
| 6 | `dp[2]` | `true` |
| 7 | `dp[4]` | `true` |

Final result: **`true`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
