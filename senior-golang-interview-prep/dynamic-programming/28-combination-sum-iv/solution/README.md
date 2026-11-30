# Q28. 377. Combination Sum IV — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Count ordered sequences of distinct positive numbers that sum to target.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | ways(amount): ordered sequences totaling amount |
| Choice / recurrence | Sum ways(amount-number) for each usable number |
| Base case | ways(0)=1 for the empty sequence |

## Small example

```go
solveRecursive([]int{1,2},3) // 3
```

| Amount with [1,2] | Recurrence | Count |
| --- | --- | --- |
| 0 | Empty sequence | 1 |
| 1 | ways(0) | 1 |
| 2 | ways(1)+ways(0) | 2 |
| 3 | ways(2)+ways(1) | 3: 111,12,21 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(nums []int, target int) int {
	return recurse(nums, target)
}

func recurse(nums []int, a int) int {
	if a == 0 {
		return 1
	}
	answer := 0
	for _, value := range nums {
		if value <= a {
			answer += recurse(nums, a-value)
		}
	}
	return answer
}
```

**Time:** O(k^T) for k>=2; O(T) for one value. **Space:** O(T) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(nums []int, target int) int {
	memo := make([]int, target+1)
	for position := range memo {
		memo[position] = -1
	}
	return memoHelper(nums, target, memo)
}

func memoHelper(nums []int, a int, memo []int) int {
	if a == 0 {
		return 1
	}
	if memo[a] != -1 {
		return memo[a]
	}
	answer := 0
	for _, value := range nums {
		if value <= a {
			answer += memoHelper(nums, a-value, memo)
		}
	}
	memo[a] = answer
	return answer
}
```

**Time:** O(k*T). **Space:** O(T).

## 3. Build a table

Amount is the outer loop. Each final number extends all sequences for its remainder. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

import "math/big"

func solveTabulated(nums []int, target int) int {
	dp := make([]big.Int, target+1)
	dp[0].SetInt64(1)
	for a := 1; a <= target; a++ {
		for _, value := range nums {
			if value <= a {
				dp[a].Add(&dp[a], &dp[a-value])
			}
		}
	}
	return int(dp[target].Int64())
}
```

**Time:** O(k*T) big-integer additions. **Space:** O(T) big-integer cells.

## 4. Check whether space can be reduced

The table is already one-dimensional and arbitrary number offsets prevent constant rolling storage. big.Int avoids intermediate overflow on unreachable final targets; only the final bounded answer is converted to int. Bit complexity depends on count sizes.

## Why the recurrence works

ways(a) separates ordered sequences by their final number. Each choice x appends x to every sequence for a-x. Different final numbers or preceding sequences are distinct, so their counts add. The empty sequence gives ways(0)=1. Amounts go outside the candidate-number loop; swapping these loops would count unordered combinations instead. All numbers must be positive to ensure decreasing recursion and finite sequence counts.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(k^T) for k>=2; O(T) for one value | O(T) stack |
| Memo | O(k*T) | O(T) |
| Tabulated | O(k*T) big-integer additions | O(T) big-integer cells |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Input and numeric assumptions

Use inputs within the [official statement](https://leetcode.com/problems/combination-sum-iv/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

Some intermediate counts can exceed the final answer’s bound. The relevant versions use `math/big` to keep those additions exact; the final result is converted to `int` under the statement’s answer bound. This numeric detail does not change the recurrence.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why is this count different from Coin Change II? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
