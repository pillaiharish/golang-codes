# Q27. 494. Target Sum — count take/skip choices

[Question](../README.md) · [Previous drill: Partition Equal Subset Sum](../../26-partition-equal-subset-sum/solution/README.md) · [All solutions](../../SOLUTIONS.md) · [Traces](TRACE.md) · [Tests](main_test.go)

**The supplied one-row solution is correct**, including negative targets and zero-valued items. Assign a sign to every array position and count the expressions that reach `target`.

Remember: **derive the plus-subset sum → take or skip each item → add counts → process every item → scan sums backward, including zero.**

## Five checkpoints before coding

### 1. Derive the target and reject impossible cases

Let `P` be the **sum** of the numbers given a plus sign and `N` the **sum** of those given a minus sign. Both are nonnegative sums:

```text
P + N = total
P - N = target
---------------- add the equations
2*P   = total + target
P     = (total + target) / 2
```

Choosing which **indices** belong to the plus subset determines the entire expression: chosen indices get `+`, all others get `-`. This is a one-to-one correspondence even when values repeat or equal zero. We count subsets of positions, not distinct lists of values.

The early-return guards are:

```go
if target > total || target < -total || (total+target)%2 != 0 {
    return 0
}
```

| Guard | Reason | Example |
| --- | --- | --- |
| `target > total` | Even all plus signs are too small | `[1]`, target `2` |
| `target < -total` | Even all minus signs are not negative enough | `[1]`, target `-2` |
| Odd `total+target` | No integer subset sum P exists | `[1,1]`, target `1` |

Passing the guards does not guarantee success: `[1,2,5]`, target `0`, gives `P=4`, but no subset makes 4. The DP returns zero.

**Connection to LC 416:** at `target=0`, the required subset sum is `total/2`. The feasibility condition is the same, but the outputs differ. LC 416 returns a boolean; LC 494 counts labeled sign assignments. For `[1,1]`, LC 416 returns `true`, while LC 494 with target 0 returns `2`: `+1-1` and `-1+1`. Do not divide that count by two. LC 494 also permits zeros.

### 2. Say the state in one sentence

For recursion:

> `ways(i, rem)` = How many subsets of `nums[i:]` sum to exactly `rem`?

For the table:

> `dp[i][s]` = How many subsets of the first `i` numbers sum to exactly `s`?

These are suffix and prefix views of the same subset-counting problem. Start recursion with `ways(0, P)`; read the table answer from `dp[len(nums)][P]`.

### 3. Take or skip, then add

| Choice | Recursive state | Table contribution |
| --- | --- | --- |
| Take current number | `ways(i+1, rem-nums[i])` | `dp[i-1][s-num]`, if `s >= num` |
| Skip current number | `ways(i+1, rem)` | `dp[i-1][s]` |

Both branches advance the item index, because each position is used once. Their index subsets are disjoint: one contains the current position and the other does not. **Add** their counts:

```go
take := ways(i+1, rem-nums[i])
skip := ways(i+1, rem)
return take + skip
```

When `num=0`, the next states have the same numeric remaining sum, but the choices still describe different sign assignments. Both counts must be included. Memoization may reuse the computation; it must not remove one contribution.

### 4. Finish processing the items — do not stop at remaining zero

| Recursive condition | Return | Meaning |
| --- | --- | --- |
| `i == len(nums)` and `rem == 0` | `1` | One complete subset choice was formed |
| `i == len(nums)` and `rem != 0` | `0` | The completed choice misses the sum |
| `rem < 0` | `0` | Nonnegative remaining items cannot repair an overshoot |

Unlike boolean subset existence, **`rem == 0` alone is not a successful terminal case**. For `[1,0]` and target 1, `P=1`. After taking 1, remaining sum is 0, but the last zero still has two choices:

- Take zero into the plus subset: `+1 +0`.
- Skip zero into the minus subset: `+1 -0`.

An early `return 1` would miss one expression. With strictly positive remaining items, only skipping them can preserve zero; allowing zeros is what makes that shortcut unsafe here.

In a 1D table, initialize only `dp[0]=1`; other cells start at zero. In 2D, initialize only `dp[0][0]=1`, then compute subsequent rows **including column zero**. Do not hard-code every `dp[i][0]` to 1: each processed zero doubles that count.

### 5. Compress to one row and keep sums descending

```go
for _, num := range nums {
    for s := P; s >= num; s-- {
        dp[s] += dp[s-num]
    }
}
```

`num` is the array value; `s` is a candidate subset sum. Old `dp[s]` counts skipping this item. Old `dp[s-num]` counts taking it once. Descending sums preserve the previous-item values for positive `num`.

For `num=0`, the update is `dp[s] += dp[s]`: it reads the old count twice, adds them, and stores the doubled count. The loop visits each cell once, including `s=0`. Go's `int` index then becomes `-1` and the loop ends. A special zero branch is unnecessary.

## 1. Simple recursion

All four versions use the same plus-subset transformation, with setup written directly in the function. No hidden setup helper is needed.

[01-recursion.go](01-recursion.go) · [Trace](TRACE.md#recursive)

```go
func solveRecursive(nums []int, target int) int {
	total := 0
	for _, x := range nums {
		total += x
	}
	if target > total || target < -total || (total+target)%2 != 0 {
		return 0
	}
	P := (total + target) / 2

	var ways func(i, rem int) int
	ways = func(i, rem int) int {
		if i == len(nums) {
			if rem == 0 {
				return 1
			}
			return 0
		}
		if rem < 0 {
			return 0
		}

		take := ways(i+1, rem-nums[i])
		skip := ways(i+1, rem)
		return take + skip
	}

	return ways(0, P)
}
```

**Time:** O(2^n) worst case. **Space:** O(n) stack. Both take and skip must be evaluated because we count every valid choice.

## 2. Add memoization

Cache by `(i, rem)` without changing the recurrence. Use the map's `found` result: a saved count of **zero** is still a computed answer.

[02-memoization.go](02-memoization.go) · [Trace](TRACE.md#memo)

```go
func solveMemo(nums []int, target int) int {
	total := 0
	for _, x := range nums {
		total += x
	}
	if target > total || target < -total || (total+target)%2 != 0 {
		return 0
	}
	P := (total + target) / 2

	memo := make(map[[2]int]int)
	var ways func(i, rem int) int
	ways = func(i, rem int) int {
		if i == len(nums) {
			if rem == 0 {
				return 1
			}
			return 0
		}
		if rem < 0 {
			return 0
		}

		key := [2]int{i, rem}
		if answer, found := memo[key]; found {
			return answer
		}

		take := ways(i+1, rem-nums[i])
		skip := ways(i+1, rem)
		memo[key] = take + skip
		return memo[key]
	}

	return ways(0, P)
}
```

**Time:** O(n*(P+1)), with expected constant-time map access. **Space:** O(n*(P+1)) memo plus O(n) stack. Each non-base state has `0 <= rem <= P`.

## 3. Build a 2D table

Both choices read the previous row. Notice that `s` starts at **0**, not 1: this is required for zeros and for `P=0`.

[03-tabulation.go](03-tabulation.go) · [Trace](TRACE.md#tabulated)

```go
func solveTabulated(nums []int, target int) int {
	total := 0
	for _, x := range nums {
		total += x
	}
	if target > total || target < -total || (total+target)%2 != 0 {
		return 0
	}
	P := (total + target) / 2

	// dp[i][s]: subsets of the first i numbers with sum s.
	dp := make([][]int, len(nums)+1)
	for i := range dp {
		dp[i] = make([]int, P+1)
	}
	dp[0][0] = 1

	for i := 1; i <= len(nums); i++ {
		num := nums[i-1]
		for s := 0; s <= P; s++ {
			skip := dp[i-1][s]
			take := 0
			if s >= num {
				take = dp[i-1][s-num]
			}
			dp[i][s] = take + skip
		}
	}

	return dp[len(nums)][P]
}
```

**Time:** O(n*(P+1)). **Space:** O(n*(P+1)). The ascending sum loop is safe because the current row never supplies its own predecessors.

## 4. Keep one row — the supplied solution

[04-optimized.go](04-optimized.go) · [Trace every update](TRACE.md#optimized)

```go
func solveOptimized(nums []int, target int) int {
	total := 0
	for _, x := range nums {
		total += x
	}
	if target > total || target < -total || (total+target)%2 != 0 {
		return 0
	}
	P := (total + target) / 2

	dp := make([]int, P+1)
	dp[0] = 1 // One empty subset makes sum 0.

	for _, num := range nums {
		for s := P; s >= num; s-- {
			dp[s] += dp[s-num]
		}
	}
	return dp[P]
}
```

The track calls this entry point `solveOptimized`. Rename it to `findTargetSumWays` for LeetCode; no helpers or imports are required.

**Time:** O(n*(P+1)). **Space:** O(P+1), where `P=(total+target)/2`. The `+1` matters: when `P=0`, there is still one cell and every zero must be processed. An impossible target returns after the O(n) sum pass.

Do **not** return early as soon as `dp[P] > 0`. Future items can add more expressions. Boolean existence can stop once it becomes true; counting must continue.

## Compare with Partition Equal Subset Sum

| Piece | LC 416: existence | LC 494: counting signs |
| --- | --- | --- |
| Reduced target | `total/2` after even-total check | `(total+target)/2` after range/parity checks |
| Cell type | `bool` | `int` |
| Empty-subset base | `dp[0]=true` | `dp[0]=1` |
| Combine choices | OR: `skip \|\| take` | Addition: `skip + take` |
| One-row update | `dp[s] = dp[s] \|\| dp[s-num]` | `dp[s] += dp[s-num]` |
| Loop direction | Downward | Downward, including zero for a zero item |
| Stop when recursive remaining sum is 0? | Yes, existence is proved | No, remaining zeros can multiply the count |
| Stop when target cell becomes reachable? | Safe for boolean existence | Unsafe for counting all expressions |

The reusable pattern is **state → choices → operator → base cases → update order**. Changing boolean reachability into counting also requires revisiting termination and zero initialization, not just changing three tokens.

## Examples worth remembering

| nums | target | P | Answer | What it tests |
| --- | --- | --- | --- | --- |
| `[1,1,1,1,1]` | 3 | 4 | 5 | Choose which one of five indices gets the minus sign |
| `[1]` | 1 | 1 | 1 | Basic exact match |
| `[1,0]` | 1 | 1 | 2 | Trailing zero must still be processed |
| `[0,0]` | 0 | 0 | 4 | Counts double twice at sum zero |
| `[1]` | -1 | 0 | 1 | Choose the empty plus subset: expression `-1` |
| `[0,0,1]` | -1 | 0 | 4 | Negative target with zeros |
| `[1,1]` | 1 | — | 0 | In-range target rejected by parity |
| `[1,2,5]` | 0 | 4 | 0 | Valid reduction but no matching subset |

Every zero independently doubles the count. For 20 zeros and target 0, there are `2^20 = 1,048,576` expressions.

### A short interview explanation

> Let P and N be the plus and minus sums. Since P+N=total and P-N=target, I count subsets with sum (total+target)/2. I reject targets outside [-total,total] and odd total+target. Each item is taken or skipped once, so I scan sums downward and add counts. dp[0]=1 represents the empty subset. Zeros naturally double the counts, including sum zero, and I process every item before returning the target count.

## Run and verify

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

The demo runs the four trace examples through every version. Tests retain input-preservation checks and cover guards, duplicate values, negative targets, trailing zeros, all zeros, `P=0`, and illegal item reuse. An independent oracle enumerates **sign assignments directly**, then checks all four versions for **5,460 arrays** of length 1–6 with values 0–3 and every target from `-total-1` through `total+1`: **109,224 array/target pairs**. Larger zero-count tests check the three efficient versions on 20 zeros.

Use the [official nonnegative-input contract](https://leetcode.com/problems/target-sum/). Negative array elements would invalidate the reduced nonnegative subset range and the overshoot pruning used here.
