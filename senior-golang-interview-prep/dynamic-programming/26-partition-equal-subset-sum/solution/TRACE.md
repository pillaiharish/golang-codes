# Q26. 416. Partition Equal Subset Sum — trace every variable

[Explanation and code](README.md) · [Demo runner](main.go)

All four versions use `nums = [1, 5, 11, 5]` and return `true`. The call/update records below were obtained by running temporary instrumented copies of these implementations; logging is not part of the solution files.

## Setup

| Statement / step | Value afterward |
| --- | --- |
| `total := 0` | `0` |
| Add `1` | `1` |
| Add first `5` | `6` |
| Add `11` | `17` |
| Add second `5` | `22` |
| Check `total%2 != 0` | `false`, so continue |
| `target := total / 2` | `11` |
| `dp := make([]bool, target+1)` | 12 false cells, indexed 0 through 11 |
| `dp[0] = true` | Only sum 0 is reachable |

The last three rows describe the optimized setup. Recursion passes `total/2` directly as `rem`; the 2D table allocates one row for every processed-prefix length.

## Recursive

The function takes a number first, then tries skipping it only if that branch fails.

| Step | Event | State `(i, rem)` | Result / meaning |
| --- | --- | --- | --- |
| 1 | call | `(0, 11)` | Start: need 11 from the entire array |
| 2 | call | `(1, 10)` | Took 1; need 10 |
| 3 | call | `(2, 5)` | Took the first 5; need 5 |
| 4 | call | `(3, -6)` | Taking 11 overshoots: return false |
| 5 | return | `(3, -6)` | false |
| 6 | call | `(3, 5)` | Skip 11 after its take branch failed |
| 7 | call | `(4, 0)` | Take the second 5: exact hit, even though i is at the end |
| 8 | return | `(4, 0)` | true |
| 9 | return | `(3, 5)` | true |
| 10 | return | `(2, 5)` | true |
| 11 | return | `(1, 10)` | true |
| 12 | return | `(0, 11)` | true |

The successful choices are `[1, 5, 5]`. Once a branch returns `true`, `||` skips the other branch as the calls return. The wrapper returns `true`.

## Memo

The same input follows the same six calls and return path. No state repeats on this short successful route, so there is **no cache hit in this example**. As calls return, memoization saves:

| Saved key `(i, rem)` | Answer | Why |
| --- | --- | --- |
| `(3, 5)` | `true` | Taking the final 5 completes the sum |
| `(2, 5)` | `true` | Skipping 11 reaches that successful state |
| `(1, 10)` | `true` | Taking the first 5 reaches the successful suffix |
| `(0, 11)` | `true` | Taking 1 reaches the successful suffix |

Base cases return directly without being stored. On `[2, 2, 3, 5]`, the different choices involving the two 2s both reach `(2, 4)`, which is `false`. The comma-ok map lookup reuses that saved false answer.

## Tabulated

`dp[i][s]` uses the **first i numbers**. Every `dp[i][0]` starts true; the rest of row 0 starts false. Both choices read the previous row, so scanning sums forward is safe here.

| Completed row | Current number | Reachable sums |
| --- | --- | --- |
| `dp[0]` | No item | `{0}` |
| `dp[1]` | `1` | `{0, 1}` |
| `dp[2]` | First `5` | `{0, 1, 5, 6}` |
| `dp[3]` | `11` | `{0, 1, 5, 6, 11}` |
| `dp[4]` | Second `5` | `{0, 1, 5, 6, 10, 11}` |

For example, `dp[2][10]` uses old `dp[1][10]` and `dp[1][5]`, both false. At `dp[4][10]`, old `dp[3][5]` is true, so the second 5 can extend the first one. Return `dp[4][11] = true`.

## Optimized

Here `num` is the array value and `s` is the sum being tested. Each assignment is:

```go
dp[s] = dp[s] || dp[s-num]
```

**T = true; F = false.** “Not evaluated” means Go short-circuits `||`: it does not read `dp[s-num]` when old `dp[s]` is already true. A mathematically true right operand is not necessarily an actual runtime read.

### Pass 1: `num = 1`

`s` runs from 11 down to 1. Sums 11 down to 2 stay false. At s=1, the empty subset extends to [1].

| `s` | Source index `s-num` | Old `dp[s]` | Right operand actually read | New `dp[s]` |
| --- | --- | --- | --- | --- |
| 11 | 10 | F | F | F |
| 10 | 9 | F | F | F |
| 9 | 8 | F | F | F |
| 8 | 7 | F | F | F |
| 7 | 6 | F | F | F |
| 6 | 5 | F | F | F |
| 5 | 4 | F | F | F |
| 4 | 3 | F | F | F |
| 3 | 2 | F | F | F |
| 2 | 1 | F | F | F |
| 1 | 0 | F | T | T |

After decrementing to `s=0`, `s >= num` is false and the inner loop exits. Reachable sums: `[0, 1]`.

### Pass 2: `num = 5`

`s` runs from 11 down to 5. At s=10, dp[5] is still false: this pass has not reached s=5 yet. At s=6, the previous [1] plus this 5 makes [1,5]. At s=5, this number alone becomes reachable.

| `s` | Source index `s-num` | Old `dp[s]` | Right operand actually read | New `dp[s]` |
| --- | --- | --- | --- | --- |
| 11 | 6 | F | F | F |
| 10 | 5 | F | F | F |
| 9 | 4 | F | F | F |
| 8 | 3 | F | F | F |
| 7 | 2 | F | F | F |
| 6 | 1 | F | T | T |
| 5 | 0 | F | T | T |

After decrementing to `s=4`, `s >= num` is false and the inner loop exits. Reachable sums: `[0, 1, 5, 6]`.

### Pass 3: `num = 11`

`s` runs from 11 down to 11. The inner loop runs once. This 11 alone reaches the target.

| `s` | Source index `s-num` | Old `dp[s]` | Right operand actually read | New `dp[s]` |
| --- | --- | --- | --- | --- |
| 11 | 0 | F | T | T |

After decrementing to `s=10`, `s >= num` is false and the inner loop exits. Reachable sums: `[0, 1, 5, 6, 11]`.

### Pass 4: `num = 5` (second 5)

`s` runs from 11 down to 5. At s=10, the earlier 5 can now be combined with this different 5. At s=11, old dp[11] is already true, so Go skips reading dp[6]. Mathematically [1,5,5] is another valid subset, but this boolean update does not enumerate it.

| `s` | Source index `s-num` | Old `dp[s]` | Right operand actually read | New `dp[s]` |
| --- | --- | --- | --- | --- |
| 11 | 6 | T | not evaluated | T |
| 10 | 5 | F | T | T |
| 9 | 4 | F | F | F |
| 8 | 3 | F | F | F |
| 7 | 2 | F | F | F |
| 6 | 1 | T | not evaluated | T |
| 5 | 0 | T | not evaluated | T |

After decrementing to `s=4`, `s >= num` is false and the inner loop exits. Reachable sums: `[0, 1, 5, 6, 10, 11]`.

### Complete slice evolution and return

In this table, T is true and `.` is false.

| After element | 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9 | 10 | 11 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Start | T | . | . | . | . | . | . | . | . | . | . | . |
| 1 | T | T | . | . | . | . | . | . | . | . | . | . |
| First 5 | T | T | . | . | . | T | T | . | . | . | . | . |
| 11 | T | T | . | . | . | T | T | . | . | . | . | T |
| Second 5 | T | T | . | . | . | T | T | . | . | . | T | T |

After the fourth pass, the outer loop ends. `return dp[target]` reads `dp[11]` and returns **true**. A valid partition is `[11]` and `[1, 5, 5]`.

The code contains no early return inside the outer loop. If you add `if dp[target] { return true }` immediately after the inner loop, this input stops after **pass 3**; pass 4 would then be absent from the trace.

All 26 inner-loop updates above were checked against independently enumerated subsets of the applicable processed prefix. The [module tests](main_test.go) additionally compare all four answers with exhaustive subset enumeration on 5,460 small arrays.
