# Q8. 338. Counting Bits — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Return the number of set bits for every integer from zero through n.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | bits(x): number of set bits in x |
| Choice / recurrence | bits(x>>1) + (x&1) |
| Base case | bits(0)=0 |

## Small example

```go
solveRecursive(4) // [0 1 1 2 1]
```

| i | Binary | Earlier state + low bit | Count |
| --- | --- | --- | --- |
| 1 | 1 | bits[0]+1 | 1 |
| 2 | 10 | bits[1]+0 | 1 |
| 3 | 11 | bits[1]+1 | 2 |
| 4 | 100 | bits[2]+0 | 1 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(n int) []int {
	out := make([]int, n+1)
	for index := range out {
		out[index] = recurse(index)
	}
	return out
}

func recurse(value int) int {
	if value == 0 {
		return 0
	}
	answer := recurse(value>>1) + (value & 1)
	return answer
}
```

**Time:** O(n log(n+1)). **Space:** O(log(n+1)) stack + O(n) output.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(n int) []int {
	memo := make([]int, n+1)
	for position := range memo {
		memo[position] = -1
	}
	out := make([]int, n+1)
	for index := range out {
		out[index] = memoHelper(index, memo)
	}
	return out
}

func memoHelper(value int, memo []int) int {
	if value == 0 {
		return 0
	}
	if memo[value] != -1 {
		return memo[value]
	}
	answer := memoHelper(value>>1, memo) + (value & 1)
	memo[value] = answer
	return answer
}
```

**Time:** O(n). **Space:** O(n) cache/output.

## 3. Build a table

Fill 1 through n; x>>1 is always smaller than x. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(n int) []int {
	out := make([]int, n+1)
	for index := 1; index <= n; index++ {
		out[index] = out[index>>1] + (index & 1)
	}
	return out
}
```

**Time:** O(n). **Space:** O(n) output; O(1) extra.

## 4. Check whether space can be reduced

The required n+1 answers impose O(n) output space. Tabulation already uses only constant memory beyond that output; no artificial fourth variant is added.

## Why the recurrence works

Removing the lowest binary digit leaves i>>1; i&1 tells whether that removed digit was set. That predecessor is smaller, so an ascending pass is valid. A single recursive query has no branching, but evaluating every number independently repeats work across queries. The output slice already holds all reusable counts.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(n log(n+1)) | O(log(n+1)) stack + O(n) output |
| Memo | O(n) | O(n) cache/output |
| Tabulated | O(n) | O(n) output; O(1) extra |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Input and numeric assumptions

Use inputs within the [official statement](https://leetcode.com/problems/counting-bits/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why is the predecessor always already computed? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
