# Go-specific DP tips

[DP index](README.md) · [Practice guide](PRACTICE-GUIDE.md)

## Tabulation and recursion

Tabulation often makes memory use and evaluation order clear. Memoized recursion can express sparse reachable states or matrix DFS more naturally. Go stacks grow, but recursion still consumes memory and has finite limits; do not assume tail-call elimination. Choose the implementation whose invariant you can explain and whose bounds fit the input.

## Minimum and maximum helpers

Go 1.21 introduced built-in `min` and `max`. For older toolchains, use explicitly named helpers. The examples here use `maxInt` so they do not require those built-ins.

```go
func maxInt(a, b int) int {
    if a > b {
        return a
    }
    return b
}

// Nonnegative values; an empty input returns zero.
func robRolling(nums []int) int {
    prev2, prev1 := 0, 0
    for _, x := range nums {
        cur := maxInt(prev1, prev2+x)
        prev2, prev1 = prev1, cur
    }
    return prev1
}
```

Before each iteration, `prev1` is the answer for the processed prefix and `prev2` is the answer excluding its last house. Both right-hand expressions in the parallel assignment use the old values. Confirm the total fits the chosen integer type.

## Zero is often a valid cached answer

An allocated integer slice contains zeros. A boolean slice contains false. Neither automatically distinguishes “not computed” from a real answer. A `-1` sentinel is valid only if no real answer can be negative; otherwise use a separate visited slice or a map’s presence result.

```go
// Valid for the Fibonacci exercise's nonnegative, bounded input.
func fibMemo(n int) int {
    memo := make(map[int]int)
    var solve func(int) int
    solve = func(k int) int {
        if k < 2 {
            return k
        }
        if value, ok := memo[k]; ok {
            return value
        }
        memo[k] = solve(k-1) + solve(k-2)
        return memo[k]
    }
    return solve(n)
}
```

The memo belongs to this input. A closure that calls itself needs the function variable declared before its assignment.

## Allocate independent matrix rows

Go supports fixed-size multidimensional arrays, such as `[3][4]int`. For dimensions known at runtime, a slice of slices is convenient:

```go
func newTable(rows, cols int) [][]int {
    dp := make([][]int, rows)
    for r := range dp {
        dp[r] = make([]int, cols)
    }
    return dp
}
```

Do not assign the same row slice to every row: writes would alias. A flat `[]int` with index `r*cols+c` is another option. Before reducing a matrix to `[]int`, identify which values mean the previous row, current row and previous diagonal. Copy rows or inputs when comparing mutating implementations.

## Bound sentinels and arithmetic

Do not pick `math.MaxInt32`, `math.MaxInt64` or a negative infinity blindly. `int` is architecture-dependent, a wider constant may not fit it, and adding to an extreme value can overflow. Prefer a bound derived from the problem and skip unreachable predecessors. For minimum coin count, positive integer denominations imply any reachable amount A needs at most A coins; `A+1` is a convenient sentinel when it fits and the allocation is feasible.

```go
// Assumes amount >= 0, positive coins, and amount+1 fits int and memory.
func coinChange(coins []int, amount int) int {
    inf := amount + 1
    dp := make([]int, amount+1)
    for a := 1; a <= amount; a++ {
        dp[a] = inf
        for _, c := range coins {
            if c <= a && dp[a-c] != inf && dp[a-c]+1 < dp[a] {
                dp[a] = dp[a-c] + 1
            }
        }
    }
    if dp[amount] == inf {
        return -1
    }
    return dp[amount]
}
```

Counting DP may overflow even when a final requested count fits, because intermediate counts can be larger. Check every state’s range, use `int64` where its bound suffices, and use arbitrary precision when exact counts exceed that. Apply a modulus only when the problem requests it. Product DP also needs intermediate-product bounds.

## Loop order changes the counting contract

| Goal | Outer loop | Inner loop | Reason |
| --- | --- | --- | --- |
| 0/1 subset feasibility or count | Items | Capacity descending | Read the previous item layer; do not reuse this item |
| Unbounded unordered combinations | Coins | Amount ascending | Reuse this coin while introducing each denomination once |
| Ordered sequences | Amount ascending | Candidate final numbers | Extend every smaller sequence by its final element |
| Two-budget 0/1 knapsack | Items | Both capacities descending | Prevent reusing the same item on either budget axis |

Initialize counting `ways[0]=1` for the one empty construction and feasibility `reachable[0]=true`. Trace coins `[1,2]` and target `3`: unordered combinations total 2, ordered sequences total 3. This difference is a semantic choice, not a performance optimization.

## Strings, bytes and runes

For ASCII problem inputs, direct string indexing reads bytes; converting to `[]byte` is optional if no mutation is needed. For code-point semantics, convert once to `[]rune` and size/index the table by rune count. A rune is a Unicode code point, not necessarily a complete user-perceived character. Iterating `range` over a string yields byte offsets and runes, so do not mix those offsets with rune-slice indices.

Go substring slicing does not copy character data, but map lookup hashes the substring. In Word Break, O(n²) candidate splits can involve O(n³) character hashing in a naive implementation. A maximum word length bound, trie or other deliberate representation can change that cost.

## In-place update traps

- Save both old min and old max before updating Maximum Product Subarray.
- Save the old diagonal when compressing LCS, Edit Distance or Maximal Square.
- Set a rolling grid cell to zero at an obstacle; stale path counts must not survive.
- Derive stock transitions from old-day states; charge a transaction fee once and define when a transaction counter changes.
- Avoid unsigned indices in reverse loops: they wrap after zero. Signed `int` loops with `i >= 0` are appropriate when bounds permit.

## Primary references

- [Go 1.21 language changes: min and max](https://go.dev/doc/go1.21#language)
- [Go specification: numeric types](https://go.dev/ref/spec#Numeric_types)
- [Go specification: map index expressions](https://go.dev/ref/spec#Index_expressions)
- [Go specification: assignments](https://go.dev/ref/spec#Assignments)
- [Go slices: usage and internals](https://go.dev/blog/slices-intro)
- [Go strings, bytes and runes](https://go.dev/blog/strings)

Check your installed toolchain with `go version`; these examples assume only standard language features available before the built-in min/max functions.
