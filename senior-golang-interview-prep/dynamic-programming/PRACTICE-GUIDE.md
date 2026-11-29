# How to practice dynamic programming in Go

[DP index](README.md) · [Go tips](GO-DP-TIPS.md) · [Progress tracker](NOTES.md)

## Prerequisites and small building blocks

Before Q1, be comfortable writing a function with a base case, tracing a call stack, indexing a slice and using a map lookup with its `ok` result. Before grid DP, practice creating a matrix and traversing rows and columns. Before string DP, distinguish a prefix, substring and subsequence and decide whether indices mean bytes or runes.

If a full problem feels too large, practice its state operation separately: return the maximum of two choices; sum ways from two predecessors; update one grid row; or trace take/skip on three items. Then put those operations back into the problem. The [Go doubts index](../doubts/README.md) covers declarations, zero values, slices and text representation.

## The five-pass workflow

### 1. Brute-force recursion

State the decision at each step and what input remains. Enumerate all legal choices, give every branch a termination rule, and draw a tiny call tree. Repeated calls with the same sufficient state are candidates for caching. Recursion alone does not imply DP: different states may never overlap.

### 2. Top-down memoization

Write the state in a sentence before selecting a key. Include everything that affects future choices: an index alone may be insufficient when a remaining amount, transaction count or second string position also matters. Keep the memo local to one input. Use a visited flag or a comma-ok map lookup when zero or false is a legitimate result. Count both cached states and stack depth in space complexity.

### 3. Bottom-up tabulation

Keep the same meaning of each state or explicitly document the change. Draw dependency arrows and initialize the empty/smallest cases. Fill predecessors before dependents: increasing prefix lengths, descending remaining positions, or increasing interval lengths, as appropriate. Trace one row by hand before coding.

### 4. Space optimization

Find which earlier states are still needed. Replace a full array with two variables or a matrix with one/two rows only when overwritten values are dead or saved elsewhere. Explain what each variable holds before and after an iteration. A length/cost-only solution may use less memory than a solution that must reconstruct a path, subsequence or edits.

### 5. Explain and challenge

Say the state, recurrence, base cases and order aloud, then account for **number of states × work per state**. Include sorting, binary search, string hashing, recursion stack and returned output when relevant. Generate a small counterexample to a tempting wrong implementation, such as ascending 0/1 updates or a zero-initialized all-negative maximum subarray.

The four implementation styles are a learning progression, not a rule that every interview needs four full programs. Two pointers for Is Subsequence, parity for Divisor Game, greedy unlimited-stock trading and palindrome expansion are useful alternatives. Top-down DFS is natural for Longest Increasing Path; tabulation is not universally superior.

## A worked state explanation: House Robber

Use a prefix-length state: `dp[i]` is the most money obtainable from the **first i houses**. For nonnegative house values, `dp[0]=0` and `dp[1]=nums[0]` when a house exists. For `i>=2`, either skip the last house or take it and exclude its neighbor:

`dp[i] = max(dp[i-1], nums[i-1] + dp[i-2])`.

The two choices cover every valid solution. Fill prefixes from small to large. There are `n+1` states and constant work per state, giving O(n) time. Only the two previous values are needed for the answer, so the array can become O(1) auxiliary space. An actual selection of house indices needs additional reconstruction work or storage.

## Local Go workflow

Each numbered folder starts with a question and hints. To keep your implementations independent, create a `solution/` subdirectory inside the exercise you are attempting. For Q1, run these commands from the repository root:

```sh
mkdir -p senior-golang-interview-prep/dynamic-programming/1-fibonacci-number/solution
cd senior-golang-interview-prep/dynamic-programming/1-fibonacci-number/solution
go mod init example.com/dp/fibonacci
```

Run `go mod init` once per new solution directory. Write `main.go` with your implementations and a small driver. Add table-driven cases in `main_test.go`, especially cases that would expose a wrong base case, overwritten state or duplicate count. Then run:

```sh
gofmt -w .
go test ./...
go run .
```

Use distinct names such as `fibRecursive`, `fibMemo`, `fibTable` and `fibRolling` so variants can be compared in one package. Use exhaustive or randomized tiny inputs to compare an optimized algorithm against a simple oracle; do not run exponential recursion on large inputs. Avoid sharing memo storage across separate calls or mutating test inputs between variants without copying them.

## Problem note template

Copy this into your own notes after an attempt:

| Field | My explanation |
| --- | --- |
| Problem, constraints and representation | |
| State in one sentence | |
| Choices and recurrence | |
| Base cases and impossible states | |
| Why the state is sufficient | |
| Why the evaluation order works | |
| Recursion and memoization complexity | |
| Tabulation complexity | |
| Safe space reduction and reconstruction trade-off | |
| Boundary and adversarial inputs | |
| Go-specific issue encountered | |
| Actual commands and results | |
| Hint used, remaining gap and next review | |

## Completion criteria

You can explain the state before writing code, recover the recurrence from the problem rather than memory, handle the valid edge cases, and solve a small variation without hints. Record each version and later cold recall separately in [NOTES.md](NOTES.md).
