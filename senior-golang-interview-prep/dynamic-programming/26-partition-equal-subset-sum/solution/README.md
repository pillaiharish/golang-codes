# Q26. 416. Partition Equal Subset Sum — take or skip

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Full trace](TRACE.md) · [Tests](main_test.go)

**Yes, the take/skip recursion and backward 1D loop solve this problem correctly.** The input contains positive integers. Every array position may be used at most once; two equal values at different positions are two separate items.

Remember this sentence: **find half the total; take or skip each number; scan sums backward when using one row.**

## Five checkpoints before coding

### 1. Reduce two subsets to one target

Add the numbers to get `total`. An odd total cannot split equally. Otherwise set `target = total / 2`.

If a chosen subset sums to `target`, its complement sums to `total - target`, which is also `target`. You only need to find one subset.

- `[1, 2, 3, 5]`: total `11` is odd → `false` immediately.
- `[1, 5, 11, 5]`: total `22`, target `11` → find a subset totaling `11`.
- An even total is necessary, but not sufficient: `[1, 2, 5]` has target `4`, which cannot be formed.

### 2. Say what the state means

> `canMake(i, rem)` = Can we pick a subset from `nums[i:]` that sums to exactly `rem`?

| Variable | Meaning |
| --- | --- |
| `i` | Index of the next number to consider |
| `rem` | Remaining sum still needed |
| `nums` | Unchanged input, captured by the recursive function |

The initial question is `canMake(0, target)`.

### 3. List the choices and choose the operator

| Choice | Next state | Reason |
| --- | --- | --- |
| Take `nums[i]` | `canMake(i+1, rem-nums[i])` | Spend this number and move past it |
| Skip `nums[i]` | `canMake(i+1, rem)` | Keep the remaining sum and move past it |

Both branches use `i+1`: each item is usable **once**. The question is yes/no, so success in **either** branch is enough:

```go
return canMake(i+1, rem-nums[i]) || canMake(i+1, rem)
```

Go evaluates the take branch first. If it returns `true`, `||` skips the other branch. Writing separate `take := ...` and `skip := ...` calls is also correct, but it evaluates both before returning their OR.

### 4. Derive the base cases from the question

| Condition | Return | Meaning |
| --- | --- | --- |
| `rem == 0` | `true` | Nothing is left to match: a subset has been found |
| `rem < 0` | `false` | We overshot; remaining positive numbers cannot repair it |
| `i == len(nums)` with nonzero `rem` | `false` | No numbers remain to complete the sum |

Check `rem == 0` **first**. Taking the last number can produce both `i == len(nums)` and `rem == 0`; that is a success.

### 5. Preserve one-use behavior when compressing the table

In one dimension, `dp[s]` means: **can the numbers processed so far make sum `s`?**

```go
dp[s] = dp[s] || dp[s-num]
```

- `num` is the **current array element**, not its index.
- `s` is the **candidate sum** being tested.
- Old `dp[s]` means **skip** this number: the sum was already possible.
- Old `dp[s-num]` means **take** this number: adding `num` finishes sum `s`.

Scan `s` downward so `dp[s-num]` still describes the previous set of items. The condition `s >= num` also keeps `s-num` nonnegative. A positive `num` cannot help form a smaller sum.

## 1. Simple recursion

The setup and recurrence stay in one function, matching the five checkpoints above. The local function captures `nums`; its only changing arguments are `i` and `rem`.

[01-recursion.go](01-recursion.go) · [Trace](TRACE.md#recursive)

```go
func solveRecursive(nums []int) bool {
	total := 0
	for _, x := range nums {
		total += x
	}
	if total%2 != 0 {
		return false
	}

	var canMake func(i, rem int) bool
	canMake = func(i, rem int) bool {
		if rem == 0 {
			return true
		}
		if rem < 0 || i == len(nums) {
			return false
		}
		return canMake(i+1, rem-nums[i]) || canMake(i+1, rem)
	}

	return canMake(0, total/2)
}
```

**Time:** O(2^n) worst case. **Space:** O(n) call stack. Use this version to understand the choices on small inputs.

## 2. Add memoization

Keep exactly the same state, choices and base cases. Save the answer for each `(i, rem)` so it is solved once.

The map lookup uses `found`, because **a cached `false` is an answer too**. For example, with `[2, 2, 3, 5]`, both “take the first 2, skip the second” and “skip the first 2, take the second” reach `canMake(2, 4)`. The remaining `[3, 5]` cannot form `4`; save and reuse that `false`.

[02-memoization.go](02-memoization.go) · [Trace](TRACE.md#memo)

```go
func solveMemo(nums []int) bool {
	total := 0
	for _, x := range nums {
		total += x
	}
	if total%2 != 0 {
		return false
	}

	memo := make(map[[2]int]bool)
	var canMake func(i, rem int) bool
	canMake = func(i, rem int) bool {
		if rem == 0 {
			return true
		}
		if rem < 0 || i == len(nums) {
			return false
		}

		key := [2]int{i, rem}
		if answer, found := memo[key]; found {
			return answer
		}

		memo[key] = canMake(i+1, rem-nums[i]) || canMake(i+1, rem)
		return memo[key]
	}

	return canMake(0, total/2)
}
```

**Time:** O(n*T), with expected constant-time map access. **Space:** O(n*T) saved states plus O(n) stack, where `T = total/2`. Base cases run before map access.

## 3. Build a 2D table

Now ask the question about **processed prefixes** rather than unprocessed suffixes:

> `dp[i][s]` = Can the first `i` numbers make sum `s`?

`dp[i][0] = true` for every row because the empty subset makes zero. With no items, every positive sum is false.

For row `i`, the current number is `nums[i-1]`. Both take and skip read row `i-1`, so the current item cannot be used twice. This is why an ascending sum loop is safe in the **2D** version.

[03-tabulation.go](03-tabulation.go) · [Trace](TRACE.md#tabulated)

```go
func solveTabulated(nums []int) bool {
	total := 0
	for _, x := range nums {
		total += x
	}
	if total%2 != 0 {
		return false
	}
	target := total / 2

	// dp[i][s]: can the first i numbers make sum s?
	dp := make([][]bool, len(nums)+1)
	for i := range dp {
		dp[i] = make([]bool, target+1)
		dp[i][0] = true
	}

	for i := 1; i <= len(nums); i++ {
		num := nums[i-1]
		for s := 1; s <= target; s++ {
			skip := dp[i-1][s]
			take := false
			if s >= num {
				take = dp[i-1][s-num]
			}
			dp[i][s] = take || skip
		}
	}

	return dp[len(nums)][target]
}
```

**Time:** O(n*T). **Space:** O(n*T).

## 4. Keep one row — the version to remember

The previous row is all we need. Reuse it by updating sums from `target` down to `num`.

[04-optimized.go](04-optimized.go) · [Trace every pass](TRACE.md#optimized)

```go
func solveOptimized(nums []int) bool {
	total := 0
	for _, x := range nums {
		total += x
	}
	if total%2 != 0 {
		return false
	}
	target := total / 2

	dp := make([]bool, target+1)
	dp[0] = true // The empty subset makes sum 0.

	for _, num := range nums {
		for s := target; s >= num; s-- {
			dp[s] = dp[s] || dp[s-num]
		}
	}
	return dp[target]
}
```

This is the supplied `canPartition` implementation with the entry point named `solveOptimized` to match this track. For LeetCode, rename it to `canPartition`; it needs no helper functions or imports. Similarly, `solveRecursive` is the supplied `canPartitionRecursive` formulation.

**Time:** O(n*T). **Space:** O(T). These bounds depend on the numeric target, not just the number of elements.

### Why backward works, and forward fails

Use a **standalone subset-sum example** with one item `[2]` and target `4`. This is not a call to `canPartition([2])`, whose target would be `1`.

| Direction | First relevant update | Later update | Outcome |
| --- | --- | --- | --- |
| Forward | `s=2`: set `dp[2]` from `dp[0]` | `s=4`: read the newly set `dp[2]` | Incorrectly uses the only `2` twice |
| Backward | `s=4`: old `dp[2]` is false | `s=2`: set `dp[2]` from `dp[0]` | Only sums `0` and `2` become reachable |

Before processing an item, assume `dp` correctly describes all earlier items. During a descending pass, every smaller index `s-num` is still unchanged. Therefore the update either keeps a subset from earlier items or adds the current item once to such a subset. This proves the invariant for the next pass.

For an actual partition counterexample, `[1, 2, 5]` has target `4`. A forward pass would reuse the first `1` to falsely mark every sum through `4` reachable. The tests cover this and `[2, 2, 3, 5]`.

## Trace the main example

For `[1, 5, 11, 5]`, `total=22` and `target=11`:

| After processing | Reachable sums up to 11 |
| --- | --- |
| No numbers | `{0}` |
| First number: `1` | `{0, 1}` |
| First `5` | `{0, 1, 5, 6}` |
| `11` | `{0, 1, 5, 6, 11}` |
| Second `5` | `{0, 1, 5, 6, 10, 11}` |

Return `dp[11]`, which is `true`. One partition is `[11]` and `[1, 5, 5]`. See [TRACE.md](TRACE.md) for setup, every inner-loop update, loop exits, and the complete slice after every pass.

The code deliberately completes all four passes so the trace matches it. An optional `if dp[target] { return true }` **after** the inner loop would return after pass 3 on this input. Once a sum is reachable, later items can always be skipped.

## Reuse the same pattern

Start every new problem with these questions: **What changes? What are the choices? What is an exact hit? Can an item be reused? Am I checking existence, counting, or optimizing?**

| Problem type | Combine take/skip | Item rule / compressed loop |
| --- | --- | --- |
| 0/1 subset existence | OR: `skip \|\| take` | Advance the item in both branches; scan sums backward |
| Count 0/1 subsets | Addition: `skip + take` | Scan sums backward; empty subset contributes one way |
| Maximize value with a capacity | `max(skip, value + take)` | Scan capacity backward; define the base for “at most capacity” |
| Minimum items for an exact target | `min(skip, 1 + take)` | Use an unreachable marker; direction depends on whether reuse is allowed |
| Unbounded coin combinations | Add counts | Take keeps the same coin index; coin outside, amount ascending inside |
| Ordered sequences | Add counts | Amount outside, choices inside; order changes what is counted |

The reusable part is the state/choice/base-case method. The operator, initialization, and loop order must match the new question.

Nearby exercises applying these ideas:

- [494. Target Sum](../../27-target-sum/README.md): convert signs to a subset target, then **count** subsets; zeros need correct counting.
- [1049. Last Stone Weight II](../../30-last-stone-weight-ii/README.md): find an attainable subset closest to half; return `total - 2*subsetSum`.
- [474. Ones and Zeroes](../../29-ones-and-zeroes/README.md): one-use items with **two capacities**, both scanned backward.
- [518. Coin Change II](../../25-coin-change-ii/README.md): reusable coins; scan amounts **forward** for each coin.

### A short interview explanation

> Equal partitions must each sum to half the total, so I reject an odd total. I then solve 0/1 subset sum: for each number, take it or skip it. `dp[0]` is true because an empty subset makes zero. I scan sums backward so a number cannot be reused during its own pass. The answer is `dp[target]`, with O(n*T) time and O(T) space.

## Run and verify

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

`main.go` runs all four versions on `[1, 5, 11, 5]`. The tests retain existing examples and input-preservation checks, add boundary/reuse cases, and compare every version with independent subset enumeration for all 5,460 arrays of length 1–6 with values 1–4. The solution files contain no trace logging.

Use the [official positive-integer input contract](https://leetcode.com/problems/partition-equal-subset-sum/). Negative numbers require a different state range and invalidate the `rem < 0` pruning and this bounded sum loop.
