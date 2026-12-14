# 04 · How do we resume a half-settled market?

**Accepted · Round 2 · D: SQS dispatch, PostgreSQL progress**

One match can close several markets at once. Each needs 95% committed outcomes in 60 seconds and all in 300. Buffer the burst without letting queue depth dictate database concurrency.

| Dispatch | Benefit | Cost |
|---|---|---|
| A · PostgreSQL job table | Workers claim the next job directly. No broker dependency. | Idle polling and competing job searches on the writer. |
| B · Message per bet | Independent retries | 500,000 messages per revision; must prove complete dispatch. |
| C · One market transaction | Atomic market visibility | Long wallet locks; a crash loses all progress. |
| D · SQS Standard per bucket | Buffer bursts; workers wait on SQS instead of searching for jobs. | Outbox, duplicate delivery, visibility delays and dead-letter recovery. Same financial writes. |

**Decision.** Persist the authenticated result, close the market and create one durable run per market/revision before acknowledging. Activate one revision per market. Start with 256 wallet-hash buckets per hot market.

Create jobs and dispatch outbox records atomically. Publish one [SQS Standard](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/standard-queues.html) pointer per job. Interleave dispatch across markets. Consumers need no queue ordering: PostgreSQL determines the active revision and checkpoint.

Lock the named job per transaction. Check revision and completion. Read up to 50 bets after its last committed wallet/bet key. Lock wallets in consistent order. Commit unique bet/revision outcomes, transfers, wallet updates, events and cursor together. Record [pending wins](05-corrections.md) at accepted odds, refund voids and close losses without another debit. Delete the message only after durable job completion.

**Recovery.** Resume from the committed cursor. Isolate persistent failures for durable retry. Require all jobs done and no missing outcomes; neither an empty poll nor an empty queue proves completion.

**Revisit.** If dispatch latency consumes the [settlement budget](../operations.md#settlement-capacity), compare direct PostgreSQL claiming. Neither approach fixes saturated wallet writes.
