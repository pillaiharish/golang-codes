# Q33. 673. Number of Longest Increasing Subsequence — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Count index-distinct subsequences whose length equals the longest strictly increasing subsequence.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | ending(index): LIS length and count ending here |
| Choice / recurrence | A longer candidate replaces length/count; an equal-length candidate adds count |
| Base case | Each element alone has length 1 and count 1 |

## Small example

```go
solveRecursive([]int{1,3,2,4}) // 2
```

| Endpoint in [1,3,2,4] | Length | Count |
| --- | --- | --- |
| 1 | 1 | 1 |
| 3 | 2 | 1 |
| 2 | 2 | 1 |
| 4 | 3 | 2 — via either 3 or 2 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

import "math/big"

func solveRecursive(nums []int) int {
	states := make([]state, len(nums))
	for index := range nums {
		states[index] = recurse(nums, index)
	}
	return totalLongest(states)
}

func recurse(nums []int, index int) state {
	answer := state{1, big.NewInt(1)}
	for otherIndex := 0; otherIndex < index; otherIndex++ {
		if nums[otherIndex] < nums[index] {
			previous := recurse(nums, otherIndex)
			candidateLength := previous.length + 1
			if candidateLength > answer.length {
				answer.length = candidateLength
				answer.count.Set(previous.count)
			} else if candidateLength == answer.length {
				answer.count.Add(answer.count, previous.count)
			}
		}
	}
	return answer
}
```

**Time:** O(n^2*2^n) conservative bound, plus big-int costs. **Space:** O(n) active states/stack and big-int digits.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The map’s comma-ok lookup checks whether a state was stored, so cached zero or false answers are reused too.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

import "math/big"

func solveMemo(nums []int) int {
	memo := make(map[int]state)
	states := make([]state, len(nums))
	for index := range nums {
		states[index] = memoHelper(nums, index, memo)
	}
	return totalLongest(states)
}

func memoHelper(nums []int, index int, memo map[int]state) state {
	if answer, ok := memo[index]; ok {
		return answer
	}
	answer := state{1, big.NewInt(1)}
	for otherIndex := 0; otherIndex < index; otherIndex++ {
		if nums[otherIndex] < nums[index] {
			previous := memoHelper(nums, otherIndex, memo)
			candidateLength := previous.length + 1
			if candidateLength > answer.length {
				answer.length = candidateLength
				answer.count.Set(previous.count)
			} else if candidateLength == answer.length {
				answer.count.Add(answer.count, previous.count)
			}
		}
	}
	memo[index] = answer
	return answer
}
```

**Time:** O(n^2) comparisons/combines. **Space:** O(n) states + stack and big-int digits.

## 3. Build a table

Keep a length/count pair per endpoint, then add counts only at the global maximum length. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

import "math/big"

func solveTabulated(nums []int) int {
	dp := make([]state, len(nums))
	for index := range nums {
		dp[index] = state{1, big.NewInt(1)}
		for otherIndex := 0; otherIndex < index; otherIndex++ {
			if nums[otherIndex] < nums[index] {
				candidateLength := dp[otherIndex].length + 1
				if candidateLength > dp[index].length {
					dp[index].length = candidateLength
					dp[index].count.Set(dp[otherIndex].count)
				} else if candidateLength == dp[index].length {
					dp[index].count.Add(dp[index].count, dp[otherIndex].count)
				}
			}
		}
	}
	return totalLongest(dp)
}
```

**Time:** O(n^2) comparisons/combines. **Space:** O(n) states and big-int digits.

## 4. Check whether space can be reduced

Arbitrary earlier endpoints remain relevant, so this implementation has no fixed-size rolling version. Plain LIS tails does not preserve multiplicities. big.Int Set copies values into an owned receiver; reassigning child pointers and mutating them would corrupt cached states.

## Small helpers used above

These are plain helpers for comparison or problem-specific preparation. Recursive and memoized versions have their own recurrence functions.

[helpers.go](helpers.go)

```go
package main

import "math/big"

type state struct {
	length int
	count  *big.Int
}

func totalLongest(states []state) int {
	best := 0
	count := new(big.Int)
	for _, s := range states {
		if s.length > best {
			best = s.length
			count.Set(s.count)
		} else if s.length == best {
			count.Add(count, s.count)
		}
	}
	return int(count.Int64())
}
```

## Why the recurrence works

Each endpoint needs both its best length and the number of index-distinct ways attaining that length. A predecessor producing a longer length replaces the count; one producing the same length adds its count. Different predecessors give distinct final predecessor indices, so adding does not double-count. Every single element starts with length 1 and count 1. Finally sum counts only at globally maximal lengths. Counts for shorter local optima can exceed the final bounded answer, so all count accumulation uses big.Int.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(n^2*2^n) conservative bound, plus big-int costs | O(n) active states/stack and big-int digits |
| Memo | O(n^2) comparisons/combines | O(n) states + stack and big-int digits |
| Tabulated | O(n^2) comparisons/combines | O(n) states and big-int digits |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Input and numeric assumptions

Use inputs within the [official statement](https://leetcode.com/problems/number-of-longest-increasing-subsequence/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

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

**Explain aloud:** When do you replace a count and when do you add it? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
