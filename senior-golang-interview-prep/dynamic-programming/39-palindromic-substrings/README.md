# Q39. 647. Palindromic Substrings

[DP index](../README.md) · [Open worked solution](solution/README.md) · [Pattern guide](../topics/05-sequences.md) · [Revision notes](../NOTES.md) · [Previous exercise](../38-longest-palindromic-substring/README.md) · [Next exercise](../40-longest-palindromic-subsequence/README.md)

**Difficulty:** Medium · **First phase:** 5 · **Pattern:** Palindrome counting

[Official problem and constraints](https://leetcode.com/problems/palindromic-substrings/)

## Your task

Count palindromic substring occurrences, including overlapping ones. Read the official constraints before choosing numeric types or allocating the table.

**Trace by hand:** s="aaa" gives 6.

## Practice progression

1. Describe the recursive choices and termination conditions; draw a small call tree. Run brute force only on tiny inputs.
2. Identify repeated states and memoize them with an explicit computed/uncomputed distinction.
3. Define a table and fill it in dependency order, explaining every boundary.
4. Reduce space where dependencies allow it. If rolling storage loses information needed for reconstruction, explain that trade-off.
5. State time and auxiliary space for each version, counting the recursion stack and output separately.

For a problem with a simpler direct, greedy, two-pointer or expansion solution, compare it after the DP exercise. Do not force four artificial implementations when a formulation does not benefit from them.

## Questions before reading hints

- Why do identical text values at different positions count separately?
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

Count every true interval in a palindrome table, or expand around all odd and even centers.

</details>

<details>
<summary>Reveal the complexity target</summary>

O(n^2) time; O(n^2) table space or O(1) auxiliary space for expansion. This is a target for the named approach, not evidence that an implementation has been completed. Include language-operation costs when relevant.

</details>

## Local practice

After your attempt, open the [worked solution and dry run](solution/README.md), [runnable Go variants](solution/01-recursion.go), and [tests](solution/main_test.go). Follow the [local Go workflow](../PRACTICE-GUIDE.md#local-go-workflow) to run the reference or create a separate attempt. Record your own results with the [problem note template](../PRACTICE-GUIDE.md#problem-note-template).
