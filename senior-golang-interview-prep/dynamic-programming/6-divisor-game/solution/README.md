# Q6. 1025. Divisor Game — simple progression

[Question](../README.md) · [All solutions](../../SOLUTIONS.md) · [Step-by-step trace](TRACE.md) · [Tests](main_test.go)

Players subtract a positive proper divisor of n in turn; decide whether the first player can force a win.

Read and write one version at a time: **recursion → memoization → tabulation → optimization**. The numbered files are separate implementations. `main.go` only runs the same example through them.

## Understand the state first

| State | Meaning |
| --- | --- |
| What to remember | win(n): can the current player force a win? |
| Choice / recurrence | Try a legal divisor x; win if win(n-x) is false |
| Base case | n=1 loses: no legal move |

## Small example

```go
solveRecursive(1) // false
```

| n | Relevant move | Outcome |
| --- | --- | --- |
| 1 | None | Lose |
| 2 | Subtract 1 → 1 | Win |
| 3 | Subtract 1 → 2 | Lose |
| 4 | Subtract 1 → 3 | Win |

Use the [execution trace](TRACE.md) to follow this module’s actual demo input through each version. The table above explains the central recurrence.

## 1. Simple recursion

Start with the base case, then write the choices from the state table. Do not add a cache yet. Follow a single branch to its base case before tracing the other branches.

[Open 01-recursion.go](01-recursion.go) · [Trace this version](TRACE.md#recursive)

```go
package main

func solveRecursive(n int) bool {
	return recurse(n)
}

func recurse(k int) bool {
	if k <= 1 {
		return false
	}
	win := false
	for value := 1; value < k; value++ {
		if k%value == 0 && !recurse(k-value) {
			win = true
			break
		}
	}
	return win
}
```

**Time:** O(n*2^n) conservative bound. **Space:** O(n) stack.

## 2. Add memoization

Keep the same recursive choices. Before solving a state, check its saved answer; after solving it, store the result. The map’s comma-ok lookup checks whether a state was stored, so cached zero or false answers are reused too.

[Open 02-memoization.go](02-memoization.go) · [Trace this version](TRACE.md#memo)

```go
package main

func solveMemo(n int) bool {
	memo := make(map[int]bool)
	return memoHelper(n, memo)
}

func memoHelper(k int, memo map[int]bool) bool {
	if k <= 1 {
		return false
	}
	if answer, ok := memo[k]; ok {
		return answer
	}
	win := false
	for value := 1; value < k; value++ {
		if k%value == 0 && !memoHelper(k-value, memo) {
			win = true
			break
		}
	}
	memo[k] = win
	return win
}
```

**Time:** O(n^2). **Space:** O(n).

## 3. Build a table

Fill smaller numbers before larger numbers. Stop checking moves when one reaches a losing state. Replace recursive calls with already-filled entries.

[Open 03-tabulation.go](03-tabulation.go) · [Trace this version](TRACE.md#tabulated)

```go
package main

func solveTabulated(n int) bool {
	dp := make([]bool, n+1)
	for k := 2; k <= n; k++ {
		for value := 1; value < k; value++ {
			if k%value == 0 && !dp[k-value] {
				dp[k] = true
				break
			}
		}
	}
	return dp[n]
}
```

**Time:** O(n^2). **Space:** O(n).

## 4. Reduce space or use a simpler alternative

Parity is a proof-based alternative. Cached false values use comma-ok presence checks, so losing states are not recomputed.

[Open 04-optimized.go](04-optimized.go) · [Trace this version](TRACE.md#optimized)

```go
package main

func solveOptimized(n int) bool { return n%2 == 0 }
```

**Time:** O(1). **Space:** O(1).

## Why the recurrence works

win(k) is true if a legal divisor move leaves the opponent a losing state. One such move suffices; if all successors win, this state loses. The base k=1 has no move. For the shortcut, even k can subtract 1 to reach an odd value. Every divisor of odd k is odd, so every move from an odd k reaches an even value. Induction starting at 1 proves even states win and odd states lose.

## Compare the versions

| Version | Time | Space, including recursion |
| --- | --- | --- |
| Recursive | O(n*2^n) conservative bound | O(n) stack |
| Memo | O(n^2) | O(n) |
| Tabulated | O(n^2) | O(n) |
| Optimized | O(1) | O(1) |

Unless stated otherwise, n is input length; m/n are the two string or grid dimensions. Other symbols are defined in the problem-specific notes below. Space excludes input; output is called out when it dominates. Big-integer bounds count arithmetic operations/cells; their bit length adds cost.

## Edge cases and implementation notes

Parity is a proof-based alternative. Cached false values use comma-ok presence checks, so losing states are not recomputed.

Use inputs within the [official statement](https://leetcode.com/problems/divisor-game/) unless an extension is described here. All versions preserve input. String indexing uses bytes for the stated ASCII constraints. The small recursive demo is for learning; check its complexity before trying large inputs.

## Run, trace, then rewrite

From this `solution/` directory:

```sh
go run .
go test ./...
go vet ./...
```

Use `go run .` to include the numbered source files and helpers. Read the [trace](TRACE.md), cover the code, and rebuild each version yourself. When adapting to LeetCode, rename the chosen `solve...` entry point to the required signature and include its helper functions/imports. Do not paste multiple `package main` lines into one file.

The [tests](main_test.go) compare every version with expected answers and check input preservation. `bash verify.sh` from the [DP directory](../../README.md) verifies all 56 modules. Go 1.20 or later is supported; only standard-library packages are used.

**Explain aloud:** Why does one move to a losing state suffice? Then state the base case, dependency order, and time/space cost. Record your own attempt in [NOTES.md](../../NOTES.md).
