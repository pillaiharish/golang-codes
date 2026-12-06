# Q27. 494. Target Sum — trace counting and zeros

[Explanation and code](README.md) · [Demo runner](main.go) · [Previous drill's trace](../../26-partition-equal-subset-sum/solution/TRACE.md)

Records below come from temporary instrumented copies of the four implementations. The solution files contain no logging. All displayed one-row updates were checked against independent enumeration of subsets of the processed prefix.

## Setup

| Input | total | Guard result | P | Initial one-row dp | Answer |
| --- | --- | --- | --- | --- | --- |
| `[1,1,1,1,1]`, target 3 | 5 | In range; 5+3 is even | 4 | `[1,0,0,0,0]` | 5 |
| `[1,0]`, target 1 | 1 | In range; 1+1 is even | 1 | `[1,0]` | 2 |
| `[0,0]`, target 0 | 0 | In range; 0+0 is even | 0 | `[1]` | 4 |
| `[1]`, target -1 | 1 | In range; 1-1 is even | 0 | `[1]` | 1 |

`dp[0]=1` means one empty subset, before any items have been processed.

## Recursive

Follow `[1,0]`, target 1, so `P=1`. We start with `ways(0,1)` and take first, then skip. Unlike OR, addition evaluates both branches.

| Step | Event | `(i, rem)` | Returned count |
| --- | --- | --- | --- |
| 1 | call | `(0, 1)` | — |
| 2 | call | `(1, 0)` | — |
| 3 | call | `(2, 0)` | — |
| 4 | return | `(2, 0)` | 1 |
| 5 | call | `(2, 0)` | — |
| 6 | return | `(2, 0)` | 1 |
| 7 | return | `(1, 0)` | 2 |
| 8 | call | `(1, 1)` | — |
| 9 | call | `(2, 1)` | — |
| 10 | return | `(2, 1)` | 0 |
| 11 | call | `(2, 1)` | — |
| 12 | return | `(2, 1)` | 0 |
| 13 | return | `(1, 1)` | 0 |
| 14 | return | `(0, 1)` | 2 |

At `ways(1,0)`, taking the zero and skipping the zero each reaches `ways(2,0)=1`. Thus `ways(1,0)=1+1=2`. Stopping at `rem==0` before processing the zero would incorrectly return 1. The branch that skips the first 1 contributes zero, so the full answer is **2**.

## Memo

Use `[0,0]`, target 0. This makes a repeated **nonterminal** state visible:

| Step | Event | `(i, rem)` | Returned / cached count |
| --- | --- | --- | --- |
| 1 | call | `(0, 0)` | — |
| 2 | call | `(1, 0)` | — |
| 3 | call | `(2, 0)` | — |
| 4 | return | `(2, 0)` | 1 |
| 5 | call | `(2, 0)` | — |
| 6 | return | `(2, 0)` | 1 |
| 7 | return | `(1, 0)` | 2 |
| 8 | call | `(1, 0)` | — |
| 9 | memo hit | `(1, 0)` | 2 |
| 10 | return | `(1, 0)` | 2 |
| 11 | return | `(0, 0)` | 4 |

`ways(1,0)` returns 2 and is cached. At `ways(0,0)`, taking or skipping the first zero both need that state. Reuse its **computation**, then add its contribution twice: `2+2=4`. The four expressions are `+0+0`, `+0-0`, `-0+0`, and `-0-0`.

## Tabulated

For five ones and target 3, `P=4`. Each new row adds skip and take counts from the previous row:

| Processed items | sum 0 | sum 1 | sum 2 | sum 3 | sum 4 |
| --- | --- | --- | --- | --- | --- |
| 0 | 1 | 0 | 0 | 0 | 0 |
| 1 | 1 | 1 | 0 | 0 | 0 |
| 2 | 1 | 2 | 1 | 0 | 0 |
| 3 | 1 | 3 | 3 | 1 | 0 |
| 4 | 1 | 4 | 6 | 4 | 1 |
| 5 | 1 | 5 | 10 | 10 | 5 |

The answer is `dp[5][4]=5`. Because each 1 is a different array position, there are five choices of the single index outside the plus subset.

For `[1,0]`, the rows are `[1,0] → [1,1] → [2,2]`. The last row's **column zero** doubles too. For `[0,0]`, the single-column table is `[1] → [2] → [4]`. These values require computing `s=0`, not setting every row's first cell to 1.

## Optimized

The update is `dp[s] += dp[s-num]`. Both right-hand values are the old values at the moment the statement runs. For zero they are the **same cell**, read before it is doubled.

### Five ones: every pass for target 3

`total=5`, `P=4`, and `dp` starts as `[1,0,0,0,0]`. For every `num=1`, `s` visits 4, 3, 2, 1; it stops at 0 because `0 >= 1` is false.

| Pass | num | s | Old dp[s] (skip) | Old dp[s-num] (take) | New dp[s] |
| --- | --- | --- | --- | --- | --- |
| 1 | 1 | 4 | 0 | 0 | 0 |
| 1 | 1 | 3 | 0 | 0 | 0 |
| 1 | 1 | 2 | 0 | 0 | 0 |
| 1 | 1 | 1 | 0 | 1 | 1 |
| 2 | 1 | 4 | 0 | 0 | 0 |
| 2 | 1 | 3 | 0 | 0 | 0 |
| 2 | 1 | 2 | 0 | 1 | 1 |
| 2 | 1 | 1 | 1 | 1 | 2 |
| 3 | 1 | 4 | 0 | 0 | 0 |
| 3 | 1 | 3 | 0 | 1 | 1 |
| 3 | 1 | 2 | 1 | 2 | 3 |
| 3 | 1 | 1 | 2 | 1 | 3 |
| 4 | 1 | 4 | 0 | 1 | 1 |
| 4 | 1 | 3 | 1 | 3 | 4 |
| 4 | 1 | 2 | 3 | 3 | 6 |
| 4 | 1 | 1 | 3 | 1 | 4 |
| 5 | 1 | 4 | 1 | 4 | 5 |
| 5 | 1 | 3 | 4 | 6 | 10 |
| 5 | 1 | 2 | 6 | 4 | 10 |
| 5 | 1 | 1 | 4 | 1 | 5 |

The slice after each pass is the same as the completed rows of the 2D table above. In the final pass, `dp[4]` changes from 1 to `1+4=5`. Although it was already positive after pass 4, returning then would have missed four expressions.

Descending order prevents one array position from being counted more than once. For example, on the first pass `dp[2]` reads the old zero at `dp[1]`, before `dp[1]` becomes 1.

### Trailing zero: [1,0], target 1

Start with `P=1` and `dp=[1,0]`:

| Pass | num | s | Old dp[s] | Old dp[s-num] | New dp[s] |
| --- | --- | --- | --- | --- | --- |
| 1 | 1 | 1 | 0 | 1 | 1 |
| 2 | 0 | 1 | 1 | 1 | 2 |
| 2 | 0 | 0 | 1 | 1 | 2 |

After 1, the slice is `[1,1]`. For zero, both cells double, giving `[2,2]`. At `s=0`, `dp[0] += dp[0]` changes 1 to 2. Then `s--` makes `s=-1`, which fails `s >= 0`, so the loop ends. Return `dp[1]=2`.

### All zeros: [0,0], target 0

Start with `P=0` and `dp=[1]`. Each zero visits the single cell once:

| Pass | num | s | Old dp[0] | Old source dp[0] | New dp[0] |
| --- | --- | --- | --- | --- | --- |
| 1 | 0 | 0 | 1 | 1 | 2 |
| 2 | 0 | 0 | 2 | 2 | 4 |

Return `dp[0]=4`. Testing only positive sums or returning 1 immediately at remaining sum zero would lose these choices.

### Negative target: [1], target -1

Here `P=(1-1)/2=0` and `dp=[1]`. The only number is 1, so the initial inner-loop condition `s=0 >= num=1` is false: there are no updates. Return `dp[0]=1`, representing the empty plus subset and expression `-1`.

## Guard examples

| Input | Why it returns zero before allocating a table |
| --- | --- |
| `[1]`, target 2 | `target > total` |
| `[1]`, target -2 | `target < -total` |
| `[1,1]`, target 1 | `(total+target)%2 = 1` |

All four implementations agree on the four demo answers: **5, 2, 4, 1**. All **25** one-row updates across these demos were checked against independent subset counts. The tests compare final answers with direct sign enumeration over **109,224 array/target pairs**, including impossible and negative targets.
