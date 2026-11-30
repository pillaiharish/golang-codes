# Q30. 1049. Last Stone Weight II — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Minimize the remaining weight after repeatedly replacing two stones by their absolute difference.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(index,capacity): largest subset weight not exceeding capacity |
| Choice / recurrence | Skip the stone, or include it if it fits |
| Base case | No remaining stones gives 0 |

## Small example

```go
solveRecursive([]int{1,2,4}) // 1
```

| Stones [1,2,4] | Best subset ≤3 |
| --- | --- |
| None | 0 |
| 1 | 1 |
| 2 | 3 |
| 4 | Still 3 |
| Residue | 7-2*3=1 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(stones []int) int {
	s := total(stones)
	return s - 2*recurse(stones, 0, s/2)
}

func recurse(stones []int, index, left int) int {
	if index == len(stones) {
		return 0
	}
	answer := recurse(stones, index+1, left)
	if stones[index] <= left {
		answer = maxInt(answer, stones[index]+recurse(stones, index+1, left-stones[index]))
	}
	return answer
}
```

**Time:** O(2^n). **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(stones []int) int {
	s := total(stones)
	memo := make([][]int, len(stones)+1)
	for row := range memo {
		memo[row] = make([]int, s/2+1)
		for col := range memo[row] {
			memo[row][col] = -1
		}
	}
	return s - 2*memoHelper(stones, 0, s/2, memo)
}

func memoHelper(stones []int, index, left int, memo [][]int) int {
	if index == len(stones) {
		return 0
	}
	if memo[index][left] != -1 {
		return memo[index][left]
	}
	answer := memoHelper(stones, index+1, left, memo)
	if stones[index] <= left {
		answer = maxInt(answer, stones[index]+memoHelper(stones, index+1, left-stones[index], memo))
	}
	memo[index][left] = answer
	return answer
}
```

**Time:** O(n*S). **Space:** O(n*S).

## 3. Build a table

Aim for capacity sum/2, then return sum-2*best. Descend capacities in the compressed version. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(stones []int) int {
	s := total(stones)
	target := s / 2
	dp := make([][]int, len(stones)+1)
	for index := range dp {
		dp[index] = make([]int, target+1)
	}
	for index, value := range stones {
		for a := 0; a <= target; a++ {
			dp[index+1][a] = dp[index][a]
			if value <= a {
				dp[index+1][a] = maxInt(dp[index+1][a], value+dp[index][a-value])
			}
		}
	}
	return s - 2*dp[len(stones)][target]
}
```

**Time:** O(n*S). **Space:** O(n*S).

## 4. Reduce space or use a simpler alternative

Descending capacity ensures each stone is selected at most once. The table stores the maximum used weight under a capacity, so an all-zero initialization is valid.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(stones []int) int {
	s := total(stones)
	target := s / 2
	dp := make([]int, target+1)
	for _, value := range stones {
		for a := target; a >= value; a-- {
			dp[a] = maxInt(dp[a], value+dp[a-value])
		}
	}
	return s - 2*dp[target]
}
```

**Time:** O(n*S). **Space:** O(S).

## Small helpers used above

These are plain helpers for comparison or problem-specific preparation. Recursive and memoized versions have their own recurrence functions.

[helpers.go](helpers.go)

```go
package main

func total(stones []int) int {
	s := 0
	for _, value := range stones {
		s += value
	}
	return s
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
```

## Why the recurrence works

Every smash computes a difference, so the final residue can be viewed as an absolute signed sum of original weights. To minimize it, split total S into groups P and S-P with P as close as possible to S/2. An optimal partition can be reduced by smashing opposite-group stones: if one group empties with multiple stones in the other, moving a smaller residual to the other side would improve the optimal difference; hence the optimum is attainable as one residue (or zero). The DP maximizes attainable P≤S/2 using each stone once, then returns S-2P.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^n) | O(n) stack |
| Memo | O(n*S) | O(n*S) |
| Tabulated | O(n*S) | O(n*S) |
| Optimized | O(n*S) | O(S) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Descending capacity ensures each stone is selected at most once. The table stores the maximum used weight under a capacity, so an all-zero initialization is valid.

Use inputs within the [official statement](https://leetcode.com/problems/last-stone-weight-ii/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** How does a partition near half the total relate to the residual? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
