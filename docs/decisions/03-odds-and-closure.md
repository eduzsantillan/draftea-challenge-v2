# 03 · Reserve a price, then check market admission

**Accepted · Round 2 · Compare-and-reserve with shared market locks**

A price guarantee does not authorize a late bet. A market lock cannot guarantee a price.

**Consent.** At 2.00 → 1.30 return `ODDS_CHANGED` with reason, both prices, revised gross return and offer ID. No bet, debit or open transaction while awaiting confirmation. Recheck on confirmation. Only [active standing consent](../assumptions.md) permits a price change within its cap, measured from the original odds. Never change the stake or selection.

| Price mechanism | Benefit | Tradeoff |
|---|---|---|
| A · Guarantee at display | Verify locally at submission | Protects the earlier price instead of detecting a move. |
| B · Compare and reserve on submission | Atomically checks and holds authorized terms | Provider latency and outages affect placement. |
| C · Local odds feed | Fast, no provider call | Missed changes during lag; cannot guarantee a price. |
| D · Reserve then confirm externally | Provider explicitly owns final acceptance | Requires pending bets, timeout reconciliation and release of unused holds. |

**Choose B.** Request both a binding price and admission authorization in one call before opening a transaction. Recover timeouts with the same attempt ID; never substitute cached prices.

| Closure mechanism | Benefit | Tradeoff |
|---|---|---|
| 1 · Shared lock on a market admission row | Concurrent placements; closing UPDATE must wait | A popular market concentrates lock traffic. |
| 2 · Transaction-level advisory locks | Avoids shared row-lock bookkeeping | Every writer must honor the same locking protocol. |
| 3 · One ordered command stream per market | Explicit order and replay | Hot partition and queue latency on the placement path. |

**Choose 1.** Lock [one admission row per market](../data-and-events.md#market-admission) with `FOR SHARE`, separate from price ticks. Close first: no bet. Placement first: close waits, then settlement reads all committed bets in a fresh transaction.

**Cutoff.** Assume issued authorizations survive provider suspension until expiry. At the final locked check, require an unexpired grant and the same open market version. Local suspension or closure vetoes the grant. If grants are revocable, revisit option D. Benchmark close delay; test option 2 if row contention limits throughput.
