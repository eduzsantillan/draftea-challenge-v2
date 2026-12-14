# 02 · Authorize spending with a conditional update

**Accepted · Round 1 · Option A**

Two independent 8,000-centavo stakes race for 10,000 centavos. A transaction around an ordinary read followed by an unconditional write does not protect that balance.

| Strategy | Benefit | Cost |
|---|---|---|
| A · Conditional UPDATE at Read Committed | One statement checks funds and spends them. Different wallets do not compete for the same wallet row. | Hot wallets serialize. A rejected update alone cannot distinguish frozen from underfunded. |
| B · SELECT FOR UPDATE, then write | Inspect locked state in Go for precise rejection reasons. | Extra query and a lock held through application checks. |
| C · Compare a version before writing | Validate in Go without locking the initial read. | Recompute after a conflict, even if both spends fit. |
| D · Serializable | Protect broader constraints if all relevant writers participate. | Serialization failures require whole-transaction retries. |

**Decision.** Stakes and withdrawal holds use the [same guarded update](../data-and-events.md#wallet-spend-contract). The UPDATE locks the matching wallet row until transaction end. No separate lock query. If the first debit commits, PostgreSQL checks the second against 2,000 remaining and declines it. If the first rolls back, the second can succeed. Keep external calls outside the transaction.

Use balanced, immutable transfers as financial truth. Maintain the wallet row synchronously as a projection. A transfer names a debit account, a credit account, one amount and one currency. A mutable balance alone is cheaper but cannot independently explain a correction. Rebuild from ordered transfers, not an event broker.

Claim a unique owner/operation/request key before mutation. Store canonical input and the terminal response in the same transaction. Replay identical input, reject changed input. A rolled-back attempt leaves no claim.

**Revisit** if spend limits span multiple wallets or currencies. First identify the new invariant and all writers; consider explicit ordered locks or Serializable, not a stronger isolation level in only one endpoint.

**Evidence required.** Race independent database connections, replay a concurrent duplicate and recompute funds from transfers. Check the ledger and event counts, not just the returned status.

PostgreSQL: [concurrent updates](https://www.postgresql.org/docs/current/transaction-iso.html#XACT-READ-COMMITTED) · [row locks](https://www.postgresql.org/docs/current/explicit-locking.html#LOCKING-ROWS) · [serialization retries](https://www.postgresql.org/docs/current/mvcc-serialization-failure-handling.html)
