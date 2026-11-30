# Q12. 91. Decode Ways — execution trace

[Explanation and code](README.md) · [Demo runner](main.go)

Input passed to each version:

```go
"111"
```

Expected result: `3`.

These records come from running temporary instrumented copies of the numbered source files. The solution files themselves contain no logging framework. Calls show integer state arguments; arrays and strings are the unchanged inputs above. A return belongs to the most recently entered call that has not returned yet. Table/rolling records show a value immediately after its assignment. Zero-initialized cells may not appear until they are explicitly changed.

## Recursive

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveRecursive()` | — |
| 2 | `call decodeRecursive(index=0)` | — |
| 3 | `call decodeRecursive(index=1)` | — |
| 4 | `call decodeRecursive(index=2)` | — |
| 5 | `call decodeRecursive(index=3)` | — |
| 6 | `return decodeRecursive` | `1` |
| 7 | `return decodeRecursive` | `1` |
| 8 | `call decodeRecursive(index=3)` | — |
| 9 | `return decodeRecursive` | `1` |
| 10 | `return decodeRecursive` | `2` |
| 11 | `call decodeRecursive(index=2)` | — |
| 12 | `call decodeRecursive(index=3)` | — |
| 13 | `return decodeRecursive` | `1` |
| 14 | `return decodeRecursive` | `1` |
| 15 | `return decodeRecursive` | `3` |
| 16 | `return solveRecursive` | `3` |

Final result: **`3`**.

## Memo

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `call solveMemo()` | — |
| 2 | `call decodeMemo(index=0)` | — |
| 3 | `call decodeMemo(index=1)` | — |
| 4 | `call decodeMemo(index=2)` | — |
| 5 | `call decodeMemo(index=3)` | — |
| 6 | `return decodeMemo` | `1` |
| 7 | `return decodeMemo` | `1` |
| 8 | `call decodeMemo(index=3)` | — |
| 9 | `return decodeMemo` | `1` |
| 10 | `return decodeMemo` | `2` |
| 11 | `call decodeMemo(index=2)` | — |
| 12 | `memo hit` | `reuse saved answer` |
| 13 | `return decodeMemo` | `1` |
| 14 | `return decodeMemo` | `3` |
| 15 | `return solveMemo` | `3` |

Final result: **`3`**.

## Tabulated

The table counts prefixes: dp[0]=1. At each prefix length, add a legal final one-digit or two-digit code.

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

## Optimized

The rolling version retains the last two prefix counts. Compute current before shifting them. Tests include standalone zero, invalid pairs, and 10/20 where zero is legal only in the pair.

| Step | Call or update | Value / action |
| --- | --- | --- |
| 1 | `start` | `solveOptimized` |
| 2 | `prev2` | `0` |
| 3 | `prev1` | `1` |
| 4 | `current` | `0` |
| 5 | `current` | `1` |
| 6 | `prev2` | `1` |
| 7 | `prev1` | `1` |
| 8 | `current` | `0` |
| 9 | `current` | `1` |
| 10 | `value` | `11` |
| 11 | `current` | `2` |
| 12 | `prev2` | `1` |
| 13 | `prev1` | `2` |
| 14 | `current` | `0` |
| 15 | `current` | `2` |
| 16 | `value` | `11` |
| 17 | `current` | `3` |
| 18 | `prev2` | `2` |
| 19 | `prev1` | `3` |

Final result: **`3`**.

Try changing one value in `main.go`, predict which state changes first, then run the program and check your final answer. The trace above is a recorded example, not runtime logging enabled in the solution.
