# Phase 7: Stock trading and state machines

[DP index](../README.md) · [All pattern guides](README.md) · [Progress tracker](../NOTES.md)

## Building blocks

Revisit Stock I as a single-transaction scan, then derive holding and nonholding states for unlimited transactions. `cash` means best profit with no share; `hold` means best profit while owning one share. For the unlimited no-fee case, new cash is `max(oldCash,oldHold+price)` and new hold is `max(oldHold,oldCash-price)`.

For a fee, subtract it once, either on buying or selling consistently. Cooldown needs more information than holding/not-holding: distinguish a sale today from a state allowed to buy. With old-day states, `hold=max(oldHold,oldRest-price)`, `sold=oldHold+price`, and `rest=max(oldRest,oldSold)`. The answer excludes holding; initialize the first day explicitly and treat impossible states without unsafe arithmetic.

For bounded transactions, add a count dimension. Define whether the counter advances on buy or sell and use that convention throughout. With completed sells as the counter, selling advances it; buying does not. At most two transactions is a fixed-size case; at most k uses O(k) rolling state. If k is at least half the number of days, the cap cannot restrict the unlimited case.

## Checkpoint

- Name each state in plain language and list its legal transitions.
- Explain why a cooldown sale cannot fund a buy on the next day.
- Trace a fee without charging it twice.
- Handle no profitable trade, k=0 and relevant empty/single-day cases.

## Exercise index

| Exercise | Problem | Difficulty | Worked solution |
| --- | --- | --- | --- |
| Q9 | [121. Best Time to Buy and Sell Stock](../9-best-time-to-buy-and-sell-stock/README.md) | Easy | [Explanation](../9-best-time-to-buy-and-sell-stock/solution/README.md) · [Code](../9-best-time-to-buy-and-sell-stock/solution/01-recursion.go) |
| Q46 | [122. Best Time to Buy and Sell Stock II](../46-best-time-to-buy-and-sell-stock-ii/README.md) | Medium | [Explanation](../46-best-time-to-buy-and-sell-stock-ii/solution/README.md) · [Code](../46-best-time-to-buy-and-sell-stock-ii/solution/01-recursion.go) |
| Q47 | [309. Best Time to Buy and Sell Stock with Cooldown](../47-best-time-to-buy-and-sell-stock-with-cooldown/README.md) | Medium | [Explanation](../47-best-time-to-buy-and-sell-stock-with-cooldown/solution/README.md) · [Code](../47-best-time-to-buy-and-sell-stock-with-cooldown/solution/01-recursion.go) |
| Q48 | [714. Best Time to Buy and Sell Stock with Transaction Fee](../48-best-time-to-buy-and-sell-stock-with-transaction-fee/README.md) | Medium | [Explanation](../48-best-time-to-buy-and-sell-stock-with-transaction-fee/solution/README.md) · [Code](../48-best-time-to-buy-and-sell-stock-with-transaction-fee/solution/01-recursion.go) |
| Q49 | [123. Best Time to Buy and Sell Stock III](../49-best-time-to-buy-and-sell-stock-iii/README.md) | Hard | [Explanation](../49-best-time-to-buy-and-sell-stock-iii/solution/README.md) · [Code](../49-best-time-to-buy-and-sell-stock-iii/solution/01-recursion.go) |
| Q50 | [188. Best Time to Buy and Sell Stock IV](../50-best-time-to-buy-and-sell-stock-iv/README.md) | Hard | [Explanation](../50-best-time-to-buy-and-sell-stock-iv/solution/README.md) · [Code](../50-best-time-to-buy-and-sell-stock-iv/solution/01-recursion.go) |
