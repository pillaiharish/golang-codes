# Q42. 115. Distinct Subsequences

[DP index](../README.md) · [Open worked solution](solution/README.md) · [Pattern guide](../topics/06-advanced-strings.md) · [Revision notes](../NOTES.md) · [Previous exercise](../41-edit-distance/README.md) · [Next exercise](../43-interleaving-string/README.md)

**Difficulty:** Hard · **First phase:** 6 · **Pattern:** Counting subsequence matches

[Official problem and constraints](https://leetcode.com/problems/distinct-subsequences/)

## Your task

Count index selections from source s that spell target t. Read the official constraints before choosing numeric types or allocating the table.

**Trace by hand:** s="aaaa", t="aa" gives 6.

## Practice progression

1. Describe the recursive choices and termination conditions; draw a small call tree. Run brute force only on tiny inputs.
2. Identify repeated states and memoize them with an explicit computed/uncomputed distinction.
3. Define a table and fill it in dependency order, explaining every boundary.
4. Reduce space where dependencies allow it. If rolling storage loses information needed for reconstruction, explain that trade-off.
5. State time and auxiliary space for each version, counting the recursion stack and output separately.

For a problem with a simpler direct, greedy, two-pointer or expansion solution, compare it after the DP exercise. Do not force four artificial implementations when a formulation does not benefit from them.

## Questions before reading hints

- Why must matching characters allow both use and skip branches?
- What precisely does one state mean, and which choices can change the answer?
- What is the smallest legal input? Which zero, duplicate, impossible, boundary or tie cases apply under this problem’s constraints?
- Which old values would an in-place update overwrite too early?
- Can you justify the recurrence by separating all possible final or first choices?

## Acceptance checklist

- [ ] Define the state, recurrence, base cases and evaluation order in plain language.
- [ ] Implement the applicable versions in Go and compare their outputs on small inputs.
- [ ] Check the diagnostic example and add boundary and adversarial cases.
- [ ] Explain complexity, numeric bounds and any mutation of the input.
- [ ] Re-solve without notes and record the actual result in [NOTES.md](../NOTES.md).

## Hints after your attempt

<details>
<summary>Reveal the state and recurrence direction</summary>

ways[i][0]=1; skip s[i-1], plus use it when it matches t[j-1]. Descend target indices in a 1D implementation.

</details>

<details>
<summary>Reveal the complexity target</summary>

O(m*n) time, O(len(t)) optimized auxiliary space. This is a target for the named approach, not evidence that an implementation has been completed. Include language-operation costs when relevant.

</details>

## Local practice

After your attempt, open the [worked solution and dry run](solution/README.md), [runnable Go variants](solution/01-recursion.go), and [tests](solution/main_test.go). Follow the [local Go workflow](../PRACTICE-GUIDE.md#local-go-workflow) to run the reference or create a separate attempt. Record your own results with the [problem note template](../PRACTICE-GUIDE.md#problem-note-template).
