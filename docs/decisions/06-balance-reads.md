# 06 · How fresh must a displayed balance be?

**Accepted · Round 3 · Cached background reads and authoritative explicit refreshes**

At 20 reads per placement, expect about 4,000 reads/s on a quiet weekday, 80,000/s sustained at peak and 240,000/s in a goal burst. A recent win may be visible but not spendable. The ledger explains the balance; the PostgreSQL writer alone authorizes spending.

| Read path | Benefit | Cost |
|---|---|---|
| A · Writer | Simplest current committed view | Read bursts compete with placement, settlement and release. |
| B · [Read replicas](https://www.postgresql.org/docs/current/high-availability.html) | Offload indexed reads without a cache | Replication lag can hide a debit or confirmed win. |
| C · [Versioned cache](https://learn.microsoft.com/en-us/azure/architecture/patterns/cache-aside) | Repeated reads avoid PostgreSQL | Adds stale data, invalidation and cache-outage handling. |

**Choose C for background displays.** Short cross-session lag is acceptable. Return available, pending, currency, wallet sequence and as-of time together. Advance the sequence on every visible change. Cache complete snapshots by authenticated wallet and currency. Never authorize bets or withdrawals from cache.

**Freshness.** A phone placing a bet learns the committed version in its response. Another session may briefly lag, including after a refund or win. A version check alone cannot detect an unseen commit.

**Read contract.** Open wallet or explicit refresh: use a fresh [writer query](https://www.postgresql.org/docs/current/transaction-iso.html#XACT-READ-COMMITTED), even before notifications arrive. Background reads may use bounded-age cached data. After a write or notification, require at least the trusted version. If behind, refresh from PostgreSQL with bounded concurrency. Never label a stale response current when the writer is unavailable.

**Notification boundary.** Publish the wallet version after commit. Assume the existing Notifications service can privately target the owner’s sessions; verify this before reuse. Never broadcast wallet updates on public market feeds. Without private routing, rely on authenticated balance reads. Notifications owns transport and may combine refresh hints, never financial events. Measure [propagation](../operations.md#balance-freshness) separately from the winnings hold.

**Revisit.** At burst, even 5% explicit refreshes would add 12,000 writer reads/s before cache misses. Measure the mix, reserve write capacity and limit refresh traffic. If every poll must see every commit, the asynchronous cache alone cannot satisfy that contract.
