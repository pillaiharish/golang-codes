# Q27. 494. Target Sum — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Assign a plus or minus to every nonnegative value and count assignments reaching target.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | ways(index,total): sign assignments from this position |
| Choice / recurrence | Add ways after +nums[index] and after -nums[index] |
| Base case | At the end, return 1 exactly when total equals target |

## Small example

```go
solveRecursive([]int{0,1},1) // 2
```

| Item for [0,1], target 1 | ways[0] | ways[1] |
| --- | --- | --- |
| Before items | 1 | 0 |
| Zero | 2 | 0 |
| One | 2 | 2 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(nums []int, target int) int {
	return recurse(nums, target, 0, 0)
}

func recurse(nums []int, target int, index, total int) int {
	if index == len(nums) {
		if total == target {
			return 1
		}
		return 0
	}
	answer := recurse(nums, target, index+1, total+nums[index]) + recurse(nums, target, index+1, total-nums[index])
	return answer
}
```

**Time:** O(2^n). **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The map’s comma-ok lookup checks whether a state was stored, so cached zero or false answers are reused too.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(nums []int, target int) int {
	memo := make(map[[2]int]int)
	return memoHelper(nums, target, 0, 0, memo)
}

func memoHelper(nums []int, target int, index, total int, memo map[[2]int]int) int {
	if index == len(nums) {
		if total == target {
			return 1
		}
		return 0
	}
	key := [2]int{index, total}
	if answer, ok := memo[key]; ok {
		return answer
	}
	answer := memoHelper(nums, target, index+1, total+nums[index], memo) + memoHelper(nums, target, index+1, total-nums[index], memo)
	memo[key] = answer
	return answer
}
```

**Time:** O(n*(S+1)). **Space:** O(n*(S+1)).

## 3. Build a table

For the table use subset target (sum+target)/2, after range/parity checks. Each zero doubles counts. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(nums []int, target int) int {
	goal := subsetTarget(nums, target)
	if goal < 0 {
		return 0
	}
	dp := make([][]int, len(nums)+1)
	for index := range dp {
		dp[index] = make([]int, goal+1)
	}
	dp[0][0] = 1
	for index, value := range nums {
		for a := 0; a <= goal; a++ {
			dp[index+1][a] = dp[index][a]
			if a >= value {
				dp[index+1][a] += dp[index][a-value]
			}
		}
	}
	return dp[len(nums)][goal]
}
```

**Time:** O(n*(T+1)). **Space:** O(n*(T+1)).

## 4. Reduce space or use a simpler alternative

S is the total sum; T is the transformed subset target. The official input has at most 20 numbers, so at most 2^20 sign assignments. Signed int loop indices allow the zero-item descending loop to terminate at -1.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(nums []int, target int) int {
	goal := subsetTarget(nums, target)
	if goal < 0 {
		return 0
	}
	dp := make([]int, goal+1)
	dp[0] = 1
	for _, value := range nums {
		for a := goal; a >= value; a-- {
			dp[a] += dp[a-value]
		}
	}
	return dp[goal]
}
```

**Time:** O(n*(T+1)). **Space:** O(T+1).

## Small helpers used above

These are plain helpers for comparison or problem-specific preparation. Recursive and memoized versions have their own recurrence functions.

[helpers.go](helpers.go)

```go
package main

func subsetTarget(nums []int, target int) int {
	s := 0
	for _, value := range nums {
		s += value
	}
	if target < -s || target > s || (s+target)%2 != 0 {
		return -1
	}
	return (s + target) / 2
}
```

## Why the recurrence works

Direct recursion assigns a sign to each position and caches (index,current total). Plus and minus are distinct assignments even for zero, so both branches must be counted. For tabulation, positive and negative groups satisfy P+N=S and P-N=target, giving P=(S+target)/2. Range and parity checks decide whether this subset target is possible. Each input position is a one-use item, and zeros double counts, including at amount zero.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^n) | O(n) stack |
| Memo | O(n*(S+1)) | O(n*(S+1)) |
| Tabulated | O(n*(T+1)) | O(n*(T+1)) |
| Optimized | O(n*(T+1)) | O(T+1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

S is the total sum; T is the transformed subset target. The official input has at most 20 numbers, so at most 2^20 sign assignments. Signed int loop indices allow the zero-item descending loop to terminate at -1.

Use inputs within the [official statement](https://leetcode.com/problems/target-sum/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why must a zero double the count even though it changes no sum? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
