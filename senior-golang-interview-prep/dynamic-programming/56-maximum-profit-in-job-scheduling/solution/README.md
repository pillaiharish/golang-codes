# Q56. 1235. Maximum Profit in Job Scheduling — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Choose nonoverlapping jobs for maximum total profit; a job may start exactly when another ends.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | best(index): maximum profit from this sorted job onward |
| Choice / recurrence | max(skip this job, profit+best(next compatible job)) |
| Base case | Past the last job gives 0 |

## Small example

```go
solveRecursive([]int{1,2,3},[]int{2,4,5},[]int{20,50,30}) // 70
```

| Job (start,end,profit) | Next compatible job | Suffix best |
| --- | --- | --- |
| (3,5,30) | End | 30 |
| (2,4,50) | End | max(30,50)=50 |
| (1,2,20) | (2,4,50) | max(50,20+50)=70 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(start, end, profit []int) int {
	jobs, next := prepare(start, end, profit)
	return recurse(jobs, next, 0)
}

func recurse(jobs []job, next []int, index int) int {
	if index == len(jobs) {
		return 0
	}
	answer := maxInt(recurse(jobs, next, index+1), jobs[index].profit+recurse(jobs, next, next[index]))
	return answer
}
```

**Time:** O(n log n+2^n). **Space:** O(n) jobs/successors + stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(start, end, profit []int) int {
	jobs, next := prepare(start, end, profit)
	memo := make([]int, len(jobs)+1)
	for position := range memo {
		memo[position] = -1
	}
	return memoHelper(jobs, next, 0, memo)
}

func memoHelper(jobs []job, next []int, index int, memo []int) int {
	if index == len(jobs) {
		return 0
	}
	if memo[index] != -1 {
		return memo[index]
	}
	answer := maxInt(memoHelper(jobs, next, index+1, memo), jobs[index].profit+memoHelper(jobs, next, next[index], memo))
	memo[index] = answer
	return answer
}
```

**Time:** O(n log n). **Space:** O(n).

## 3. Build a table

Sort by start time, precompute the next compatible job with binary search, and fill from right to left. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(start, end, profit []int) int {
	jobs, next := prepare(start, end, profit)
	dp := make([]int, len(jobs)+1)
	for index := len(jobs) - 1; index >= 0; index-- {
		dp[index] = maxInt(dp[index+1], jobs[index].profit+dp[next[index]])
	}
	return dp[0]
}
```

**Time:** O(n log n). **Space:** O(n).

## 4. Check whether space can be reduced

The one-dimensional suffix table is already the compact DP. A selected job may jump far ahead, so two rolling values cannot preserve all needed suffix results. Inputs must have equal lengths and start[i]<end[i]; copied job records preserve all three caller slices.

## Small helpers used above

These are plain helpers for comparison or problem-specific preparation. Recursive and memoized versions have their own recurrence functions.

[helpers.go](helpers.go)

```go
package main

import "sort"

type job struct{ start, end, profit int }

func prepare(start, end, profit []int) ([]job, []int) {
	jobs := make([]job, len(start))
	for index := range jobs {
		jobs[index] = job{start[index], end[index], profit[index]}
	}
	sort.Slice(jobs, func(index, otherIndex int) bool { return jobs[index].start < jobs[otherIndex].start })
	next := make([]int, len(jobs))
	for index := range jobs {
		next[index] = index + 1 + sort.Search(len(jobs)-index-1, func(offset int) bool { return jobs[index+1+offset].start >= jobs[index].end })
	}
	return jobs, next
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
```

## Why the recurrence works

Sort jobs by start time. best(i) either skips job i or takes its profit and jumps to the first job beginning at or after its end. These choices cover all valid schedules. Binary search finds that compatible index; equal end/start times are allowed. With strictly positive job durations, the successor index is later, so suffix recursion terminates and reverse iteration is valid. Precompute all successors once instead of searching again inside every repeated recursive call.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(n log n+2^n) | O(n) jobs/successors + stack |
| Memo | O(n log n) | O(n) |
| Tabulated | O(n log n) | O(n) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Input and numeric assumptions

Use inputs within the [official statement](https://leetcode.com/problems/maximum-profit-in-job-scheduling/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why must compatibility allow start==previous end? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
