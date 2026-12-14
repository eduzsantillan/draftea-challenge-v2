# Operations

**Operating baseline.** [Sizing](architecture.md#runtime-boundaries), alerts, recovery targets and costs need combined-load validation.

## Live placement

**99.95% over a rolling 28-day window.** Divide total correct replies by all eligible live placement requests received at ingress across matches. Exclude malformed requests, internal retries and non-live traffic. Valid declines, price changes and closed markets count as served. Timeouts, overload, 5xx and dependency failures count against the 0.05% budget even if a retry succeeds.

Monitor volume and success **per event**. Alert below 99.95% per match even if the aggregate passes. Page on a sustained spike (start at 1% errors over 5 min with ≥1,000 attempts) or failed external probes. No observations means unknown. A 30 s outage at 12k/s could fail 360k attempts, consuming the entire allowance for 720M requests.

**Server p99 <400 ms:** time ingress to response, including verification, odds and commit. Alert on a five-minute breach. Trace provider, pool and lock waits. Report human time separately.

## Workload and capacity

Three million users, 400k concurrent. Quiet → peak → burst: 200 → 4k → 12k bets/s and 4k → 80k → 240k balance reads/s. A 60 s burst brings 720k attempts.

**Hybrid scaling.** Accept some idle cost: [pre-scale](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/service-auto-scaling.html) before matches rather than react after a goal. Test 96 API, 24 settlement and 12 publisher tasks. Adjust by latency, remaining bets and oldest unsent event respectively. Cap DB connections across versions; reserve placement capacity. Scale down after queues drain.

At burst, (240k reads + 12k placements) / 96 API tasks = 2,625 requests/s per task. At an assumed 10 ms per placement transaction, placements alone occupy ~120 writer connections. Check odds-provider quota and latency separately. Never hold a database connection waiting for the provider.

**10×:** 40k sustained, 120k burst, 2.4M reads/s. Assuming provider quota and scaled API/cache, expect the single writer to saturate first. Even dedicating all [32 vCPUs](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Concepts.DBInstanceClass.Summary.html) to placement leaves 0.27 ms CPU per burst attempt before settlement. Measure CPU, write log throughput, commit waits and hot-market locks separately. Bound fallback reads, batch outbox work and resize first. If still constrained, [test sharding by wallet](../specs/implementation.md#future-work--shared-writer-capacity) with a market-close barrier. Shards cannot fix one hot wallet.

## Settlement capacity

Time each market/revision from first valid result receipt. Count distinct committed outcomes against accepted bets: **95% by 60 s; all by 300 s**. Report spendable credits separately. At 500k bets, reserving 5 s for close and dispatch requires 475k / 55 = **8,637/s**. At 10k/s, expect 95% at 52.5 s and all at 55 s without stalls. If the hot market also grows 10× to 5M bets, the same deadline needs 86,364/s. Adding queue consumers alone cannot supply that write capacity.

Simultaneous 500k + 100k + 100k markets need ≥12,091/s. Test 12 concurrent batches × 50 bets / 40 ms = 15k/s alongside placements and releases. Interleave markets. Page if remaining work / observed rate exceeds time left or a cursor stalls. Track pending value, confirmation age and release lag. Escalate missing confirmations to the provider. A 60 s hold alone breaks a 60 s credit deadline; [never release on timeout](decisions/05-corrections.md).

## Balance freshness

Target commit to background visibility p95 ≤2 s, p99 ≤5 s. Measure version lag, misses and writer fallbacks. With 5% explicit refreshes and 1% misses on the remainder, burst writer reads reach 12,000 + 2,280 = **14,280/s**. Coalesce refreshes, limit fallbacks and shed background traffic first. Cache never authorizes spending.

## Failure and recovery

- **Writer or zone loss.** Target no lost acknowledged commits and service recovery within 60 s in-region. [Aurora failover](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Concepts.AuroraHighAvailability.html) can interrupt writes. Reconnect, resolve uncertain commits by original key, never accept bets offline. Measure time to successful writes, not just promotion.
- **Corruption.** Keep continuous backups for 35 days. [Restore a new cluster](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-pitr.html) to the last good point. Reconcile later valid commits before switching. Replication also copies bad writes.
- **Worker or SQS loss.** Reserve dispatch capacity. [Extend visibility](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html) during progress. Retry unsent jobs; page on dead letters. Check revision and resume only unfinished work from PostgreSQL.
- **Kafka outage.** Preserve outbox, continue SQS. Alert on age, disk headroom and consumer lag. Resume offsets, throttle replay, deduplicate. At 1 kB each, (12k accepted bets + 15k outcomes)/s × three records each (fact, posting, hint) means 81 MB/s ingress before replication, retries, consumer reads and overlapping releases. Use three copies and require at least two in sync. Test catch-up alongside live traffic.

**Region loss · C accepted.** Replicate S3 and use a [storage-only Aurora secondary](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database-attach.console.headless.html). A running reader saves startup time, not [unreplicated commits](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database-disaster-recovery.html). Alert on lag. Stop writes and dispatch; never promote automatically.

Drill quarterly: isolate the old writer, start compute in isolation and verify checkpoints, ledger, bets and pauses. Match complete provider reports by transfer ID, amount, currency and status. Never resend an uncertain payout. Replay proven omissions once under independent approval. Rebuild queues from jobs and outbox. Measure time to safe reopening.

**Scope limit.** Assume committed history is recoverable. C cannot guarantee zero loss if the primary Region is permanently destroyed before replication. [Defer that case until after the challenge](../specs/implementation.md#future-work--permanent-region-loss). If history cannot be verified, keep financial operations stopped and escalate to Risk and Finance.

## Production access

Named staff use managed devices, [phishing-resistant MFA](https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html) and masked dashboards. No standing database access. Independently approve [task-specific elevation](https://docs.aws.amazon.com/singlesignon/latest/userguide/temporary-elevated-access.html); terminate sessions at expiry or revocation. Log actors, approvals, scope and outcomes separately.

One responder may pause dispatch or isolate a provider. Preserve holds and reconcile sent payouts by ID. Require independent approval to resume, release frozen funds, correct money or change permissions. Never rewrite history. On suspected compromise revoke access, rotate affected keys and escalate disputed funds to Risk and Finance.

Time deposit receipt to credit separately from provider delay. Alert on conflicting receipts, invalid signatures and delayed revocations. Never auto-debit disputed funds. Block unverified actions, not unrelated credits. No secrets or biometrics in logs.

**Staged canary.** Expand schemas; test both versions on shared rows, jobs and events. Off-peak, shift [HTTP weights](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/rule-action-types.html) 5% → 25% → 100%. Start one new worker per pool, then increase counts. Stop on ledger mismatch, rising errors, p99 breach or settlement risk. Revert compatible code, never transfers. Pause and fix forward if rollback weakens controls. Retire old fields after the rollback window.

## Monthly estimate

USD, 730 h, December 2026 [AWS rates](https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/using-the-aws-price-list-bulk-api-fetching-price-list-files-manually.html). N. Virginia → Oregon for pricing only; check residency and latency. Excludes external providers, shared edge security, incident capacity, support and tax.

| Primary | Mean provisioned capacity | USD/month |
|---|---|---:|
| [Aurora I/O-Optimized](https://aws.amazon.com/rds/aurora/pricing/) | 2 db.r7g.8xlarge × $5.749/h | 8,394 |
| [Fargate](https://aws.amazon.com/fargate/pricing/) | 36 Linux x86 tasks, 2 vCPU + 4 GB at $0.09874/h | 2,595 |
| [Valkey](https://aws.amazon.com/elasticache/pricing/) | 3 shards + 3 replicas, cache.r7g.xlarge at $0.3496/h | 1,531 |
| [MSK](https://aws.amazon.com/msk/pricing/) | 6 m7g.xlarge × $0.408/h + 6,000 GB × $0.10 | 2,387 |
| [Load balancer](https://aws.amazon.com/elasticloadbalancing/pricing/) | $0.0225/h + 60 LCUs × $0.008/h | 367 |
| Allowance | Egress ~$2k; SQS, logs, backups, archive, network $1–4k | 3,000–6,000 |

**Volume.** Average 400 accepted bets/s = 1.05B/month. At 21 × 1 kB replies per bet, ~22 TB out at [~$0.09/GB](https://aws.amazon.com/ec2/pricing/on-demand/). Kafka: six 1 kB facts/bet × 400/s × 72 h × three copies ≈1.87 TB.

**History per Region.** 1.5 kB/bet including indexes = 1,577 GB/month. Recent six months in Aurora: 9,461 GB × $0.225 = $2,129. Older 54 in [S3 Standard](https://aws.amazon.com/s3/pricing/): 85,147 GB at $0.023 for the first 51,200 GB then $0.022 = $1,924. Two copies cost **$8.1k vs $42.6k/month** all-Aurora, storage only. Assumes all older bytes move, no compression gain or overlap. If 20% stay online instead, storage rises to ~$15k. Measure keys, open items and [space reclaimed](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Managing.Performance.html).

| Recovery option | Add to previous row | Month 60 total |
|---|---|---:|
| A · One Region | Primary + $4,053 history | $22.3–25.3k |
| B · Copy archive | $1,924 + $32 transfer | $24.3–27.3k |
| **C · Selected** | Live DB: $2,129 + $2,550 replication | **$29–32k** |
| D · Add reader | $4,197 for one DB instance | $33.2–36.2k |

**C at month 6: $25.1–28.1k.** 10B [replicated writes](https://aws.amazon.com/rds/aurora/pricing/) at $0.20/million, 2.75 kB/write. Transfer at $0.02/GB: 27,500 GB database plus 1,577 GB once exports start. No standby application fleet.
