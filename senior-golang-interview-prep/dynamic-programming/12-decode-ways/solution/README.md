# Q12. 91. Decode Ways — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Count decodings of a digit string using 1 through 26 as letters; zero is not a standalone code.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | ways(index): decodings of the suffix starting at index |
| Choice / recurrence | Add the one-digit branch and the valid 10–26 two-digit branch |
| Base case | End of string gives 1 completed decoding; a leading 0 gives 0 |

## Small example

```go
solveRecursive("111") // 3
```

| Suffix of "111" | Calculation | Ways |
| --- | --- | --- |
| Empty | Completed decoding | 1 |
| "1" | Single digit | 1 |
| "11" | 1+1 or 11 | 2 |
| "111" | ways("11") + ways("1") | 3 |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(s string) int {

	return decodeRecursive(s, 0)
}
func decodeRecursive(s string, index int) int {
	if index == len(s) {
		return 1
	}
	if s[index] == '0' {
		return 0
	}

	oneDigit := decodeRecursive(s, index+1)
	twoDigits := 0
	if index+1 < len(s) {
		value := int(s[index]-'0')*10 + int(s[index+1]-'0')
		if value >= 10 && value <= 26 {
			twoDigits = decodeRecursive(s, index+2)
		}
	}
	ways := oneDigit + twoDigits

	return ways
}
```

**Time:** O(2^n). **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The memo starts at `-1`; valid stored answers here are nonnegative, so zero remains a valid cached answer.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(s string) int {
	memo := make([]int, len(s))
	for index := range memo {
		memo[index] = -1
	}
	return decodeMemo(s, 0, memo)
}
func decodeMemo(s string, index int, memo []int) int {
	if index == len(s) {
		return 1
	}
	if s[index] == '0' {
		return 0
	}
	if memo[index] != -1 {
		return memo[index]
	}
	oneDigit := decodeMemo(s, index+1, memo)
	twoDigits := 0
	if index+1 < len(s) {
		value := int(s[index]-'0')*10 + int(s[index+1]-'0')
		if value >= 10 && value <= 26 {
			twoDigits = decodeMemo(s, index+2, memo)
		}
	}
	ways := oneDigit + twoDigits
	memo[index] = ways
	return ways
}
```

**Time:** O(n). **Space:** O(n).

## 3. Build a table

The table counts prefixes: dp[0]=1. At each prefix length, add a legal final one-digit or two-digit code. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(s string) int {
	dp := make([]int, len(s)+1)
	dp[0] = 1
	for length := 1; length <= len(s); length++ {
		if s[length-1] != '0' {
			dp[length] += dp[length-1]
		}
		if length >= 2 {
			value := int(s[length-2]-'0')*10 + int(s[length-1]-'0')
			if value >= 10 && value <= 26 {
				dp[length] += dp[length-2]
			}
		}
	}
	return dp[len(s)]
}
```

**Time:** O(n). **Space:** O(n).

## 4. Reduce space or use a simpler alternative

The rolling version retains the last two prefix counts. Compute current before shifting them. Tests include standalone zero, invalid pairs, and 10/20 where zero is legal only in the pair.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(s string) int {
	prev2, prev1 := 0, 1
	for length := 1; length <= len(s); length++ {
		current := 0
		if s[length-1] != '0' {
			current += prev1
		}
		if length >= 2 {
			value := int(s[length-2]-'0')*10 + int(s[length-1]-'0')
			if value >= 10 && value <= 26 {
				current += prev2
			}
		}
		prev2 = prev1
		prev1 = current
	}
	return prev1
}
```

**Time:** O(n). **Space:** O(1).

## Why the recurrence works

Recursion counts decodings of s[index:]. A nonzero digit can stand alone; a pair can stand together only from 10 through 26. The table counts prefixes instead: a valid final single digit comes from dp[length-1], and a valid final pair comes from dp[length-2]. The same two disjoint choices are being counted in opposite directions.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(2^n) | O(n) stack |
| Memo | O(n) | O(n) |
| Tabulated | O(n) | O(n) |
| Optimized | O(n) | O(1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

The rolling version retains the last two prefix counts. Compute current before shifting them. Tests include standalone zero, invalid pairs, and 10/20 where zero is legal only in the pair.

Use inputs within the [official statement](https://leetcode.com/problems/decode-ways/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** When does a zero invalidate one branch but permit another? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
