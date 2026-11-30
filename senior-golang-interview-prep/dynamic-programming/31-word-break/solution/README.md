# Q31. 139. Word Break — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Decide whether a string can be segmented into dictionary words, with words reusable.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | possible(start): can s[start:] be split into dictionary words? |
| Choice / recurrence | Try a dictionary word at the front and solve the remaining suffix |
| Base case | End of string succeeds |

## Small example

```go
solveRecursive("gogo",[]string{"go"}) // true
```

| Prefix of "gogo" | Reason | Valid |
| --- | --- | --- |
| Empty | No words needed | true |
| "g" | Not a word | false |
| "go" | Empty + "go" | true |
| "gog" | No valid split | false |
| "gogo" | "go" + "go" | true |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(s string, words []string) bool {
	dict := dictionary(words)
	return recurse(s, dict, 0)
}

func recurse(s string, dict map[string]bool, index int) bool {
	if index == len(s) {
		return true
	}
	answer := false
	for otherIndex := index + 1; otherIndex <= len(s); otherIndex++ {
		if dict[s[index:otherIndex]] && recurse(s, dict, otherIndex) {
			answer = true
			break
		}
	}
	return answer
}
```

**Time:** O(n^2*2^n) conservative hashing bound. **Space:** O(n) stack + dictionary.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The map’s comma-ok lookup checks whether a state was stored, so cached zero or false answers are reused too.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(s string, words []string) bool {
	dict := dictionary(words)
	memo := make(map[int]bool)
	return memoHelper(s, dict, 0, memo)
}

func memoHelper(s string, dict map[string]bool, index int, memo map[int]bool) bool {
	if index == len(s) {
		return true
	}
	if answer, ok := memo[index]; ok {
		return answer
	}
	answer := false
	for otherIndex := index + 1; otherIndex <= len(s); otherIndex++ {
		if dict[s[index:otherIndex]] && memoHelper(s, dict, otherIndex, memo) {
			answer = true
			break
		}
	}
	memo[index] = answer
	return answer
}
```

**Time:** O(n^3) character work; O(n^2) split checks. **Space:** O(n) + dictionary.

## 3. Build a table

The table instead marks valid prefixes: a prefix succeeds when it follows a valid prefix with one dictionary word. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(s string, words []string) bool {
	dict := dictionary(words)
	dp := make([]bool, len(s)+1)
	dp[0] = true
	for end := 1; end <= len(s); end++ {
		for start := 0; start < end; start++ {
			if dp[start] && dict[s[start:end]] {
				dp[end] = true
				break
			}
		}
	}
	return dp[len(s)]
}
```

**Time:** O(n^3) character work; O(n^2) split checks. **Space:** O(n) + dictionary.

## 4. Reduce space or use a simpler alternative

L is the maximum word length capped by n; dictionary construction adds its total character cost. Go substrings do not copy bytes, but map lookup hashes their contents. The optimized variant reduces candidate lengths, not DP storage.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(s string, words []string) bool {
	dict := dictionary(words)
	limit := 0
	for _, w := range words {
		limit = maxInt(limit, len(w))
	}
	dp := make([]bool, len(s)+1)
	dp[0] = true
	for end := 1; end <= len(s); end++ {
		for size := 1; size <= limit && size <= end; size++ {
			if dp[end-size] && dict[s[end-size:end]] {
				dp[end] = true
				break
			}
		}
	}
	return dp[len(s)]
}
```

**Time:** O(n*L^2) character work; O(n*L) checks. **Space:** O(n) + dictionary.

## Small helpers used above

These are plain helpers for comparison or problem-specific preparation. Recursive and memoized versions have their own recurrence functions.

[helpers.go](helpers.go)

```go
package main

func dictionary(words []string) map[string]bool {
	d := make(map[string]bool)
	for _, w := range words {
		d[w] = true
	}
	return d
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
```

## Why the recurrence works

A valid segmentation has a first dictionary word followed by a valid suffix. Recursion tries every possible first endpoint and advances only on nonempty substrings, so words can be reused without a cycle. Cache both true and false suffix results. The table reverses the viewpoint: a valid prefix ends with a dictionary word after a valid earlier prefix. Bounding candidate word length removes splits that cannot match any dictionary entry.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(n^2*2^n) conservative hashing bound | O(n) stack + dictionary |
| Memo | O(n^3) character work; O(n^2) split checks | O(n) + dictionary |
| Tabulated | O(n^3) character work; O(n^2) split checks | O(n) + dictionary |
| Optimized | O(n*L^2) character work; O(n*L) checks | O(n) + dictionary |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

L is the maximum word length capped by n; dictionary construction adds its total character cost. Go substrings do not copy bytes, but map lookup hashes their contents. The optimized variant reduces candidate lengths, not DP storage.

Use inputs within the [official statement](https://leetcode.com/problems/word-break/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** How do you distinguish an uncomputed false result from a computed false result? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
