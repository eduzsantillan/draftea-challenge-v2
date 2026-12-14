# Agent work orders

Start at the repository root. Run one task at a time. Read the relevant decision records and assumptions. If a decision is proposed, compare the options below and ask for review before coding it. Do not silently invent a provider guarantee.

## Design rounds

For each gate, explain the failure that distinguishes the options, recommend one, state the cost and define a reversal condition. Use the selected option to update the design, data contracts and operating limits together. Do not duplicate the decision in a second record.

| Round / gate | Option A and impact | Option B and impact | Test or question that decides it |
|---|---|---|---|
| 1 · [Accepted: workload boundaries](../docs/decisions/01-transaction-boundary.md) | One Go release, separate API, settlement and publisher pools; shared writer | Independent domain releases; separate rollbacks but more contract coordination | Kill a worker under load. Verify API continuity, restart and reconcile. |
| 1 · [Accepted: spend invariant](../docs/decisions/02-money-integrity.md) | Conditional update; lock the matching wallet row during the write | Explicit lock then inspect; extra query for detailed reasons | Can a stake and a withdrawal use the same funds? |
| 2 · [03A accepted: price reservation](../docs/decisions/03-odds-and-closure.md) | Guarantee before submission; fast, protects earlier price | Compare and reserve authorized odds on submission or confirmation; extra round trip | Does a lost reply lead to a second reservation? |
| 2 · [03B accepted: closure](../docs/decisions/03-odds-and-closure.md) | Provider grant plus local shared row lock; requires non-revocation | Local cutoff only; cannot see delayed suspensions | Can closure miss a committed bet? |
| 2 · [04 accepted: settlement](../docs/decisions/04-settlement.md) | A: workers claim jobs in PostgreSQL | D selected: SQS distributes bucket IDs; PostgreSQL tracks progress | Can simultaneous markets meet their individual deadlines? |
| 2 · [05 accepted: corrections](../docs/decisions/05-corrections.md) | Immediate funds; credit exposure | Selected: pending winnings until window and confirmation; credit SLA risk | Confirm policy for late reversals after withdrawal. |
| 3 · [06 accepted: balance reads](../docs/decisions/06-balance-reads.md) | Cached background reads and writer on explicit refresh | Cached reads until an event signals a newer version; stale before delivery | Pause dispatch after a refund. Can a second device see it on request? |
| 3 · [07 accepted: downstream events](../docs/decisions/07-event-delivery.md) | SNS and a queue per team; separate replay path | Kafka selected: retained streams, independent groups, partition overhead | Lose a publish acknowledgement, isolate a consumer outage and replay one stream. |
| 3 · [08A/B accepted: customer authorization](../docs/decisions/08-withdrawal-security.md) | External face check on every withdrawal; vendor outage stops all cash-outs | Selected: targeted face checks. Reauthenticate every withdrawal on both platforms regardless of risk. | Can a routine withdrawal skip reauthentication? Can a risky one skip liveness? |
| 3 · [08C accepted: deposits](../docs/decisions/08-withdrawal-security.md) | Selected: signed provider success and local checks. Immediate spendability, no independent status check. | Query every transfer before credit; extra latency and outage dependency | What if a false credit is discovered after spending? |
| 3 · [08D accepted: five-year audit](../docs/decisions/08-withdrawal-security.md) | All PostgreSQL: simpler history queries, higher storage cost | Selected: 6 months PostgreSQL + 54 months S3 Standard; verified cutover and slower historical queries | Can we prove balances and reject old retries across both stores? |
| 3 · [08E accepted: staff access](../docs/operations.md#production-access) | Permanent roles respond faster but leave standing privileges | Selected: just-in-time access. One on-call engineer may contain; sensitive changes require independent approval. | Can one compromised staff account restart payouts, release funds or grant itself access? |
| 4 · [09 accepted: live placement availability](../docs/operations.md#live-placement) | Per-event 99.95% makes small events sensitive to one failure | Selected: 99.95% across eligible live requests over a rolling 28-day window, with per-event monitoring and alerts | Can a failing match trigger an alarm even when the aggregate passes? |

## Go proof prompt · after design review

Build only the accepted placement transaction in `src/`. Use independent PostgreSQL sessions, synthetic accounts and an isolated disposable database. Keep provider calls outside the transaction. No in-memory substitutes for database concurrency. Do not implement HTTP, a cloud deployment or downstream consumers.

1. Build the minimal migration and fixtures. Account for the opening funds in the ledger. Validate units, amount, owner and currency. Enforce uniqueness in the database, not a process-local map.
2. Race different requests for 8,000 each against 10,000 available. Synchronize contenders without sleeps. Assert one acceptance, one generic decline, 2,000 available and one stake transfer. The fixture proves insufficient funds; the guarded update does not identify a reason. Add a case where both fit. Repeat the race with a stake versus a withdrawal hold using the same spend rule, without implementing the payout provider.
3. Race identical requests with sufficient funds for both. Discard the committed response and retry. Verify the original bet ID, one transfer, one outbox record per expected fact and no extra wallet sequence. Reject reuse with a different stake.
4. Inject a failure late in the transaction. Assert no partial writes or stranded key. Retry the same intent and prove it succeeds once. Rebuild the balance from transfers and verify conservation per currency.
5. Verify lock scope with independent sessions. Hold an uncommitted debit on wallet A. Confirm a competing spend on A waits while B commits before A is released. Exercise both commit and rollback of the first debit. Use explicit synchronization, bounded deadlines and distinct request keys. Do not count lock timeouts as declines.
6. Provide one reproducible command, report the database version and run `go test -race -count=10 ./...` from `src/` against the disposable instance. Fail visibly if setup is missing. Report untested assumptions; a race detector does not prove isolation or production throughput.

## Gate 03 validation · after contract review

Use synthetic quotes and independent PostgreSQL sessions. Force both orders with synchronization, not sleeps. No live provider calls.

1. Request MXN 100 at 2.00; provider offers 1.30 instead. Assert `ODDS_CHANGED` explains the live price change, shows gross potential return MXN 200 → 130 and supports confirmation or cancellation. No debit, bet, or acceptance event while waiting or on cancellation. No locks across user interaction.
2. Block placement on the wallet until the quote expires. Fail the final check even if the transaction started in time. Assert no balance, bet, ledger or publication effects.
3. Commit close before the final check: no bet or debit survives. Reverse the order: close waits for the admitted placement, then a fresh settlement scan includes that bet once. If placement rolls back, the scan excludes it.
4. Lose the acceptance response. Replay the same request after close and expiry; return the original bet without another debit. Simulate provider suspension after authorization: the existing grant is usable only before expiry with the same locally open version. Reject new grants during suspension. Test admission immediately before expiry followed by commit after expiry; reject admission at or beyond expiry.
5. Confirm the new offer using a fresh request key under the original intent. If 1.30 is reserved and all checks pass, concurrent confirmations must yield one bet at 1.30 and one debit. If it changed again before reservation, return a fresh offer. Reject tampered terms and obsolete offers after reopening.
6. Test optional auto-accept only where enabled. An absent, revoked or outdated consent record, or a client flag alone, must not bypass confirmation. With valid consent, verify recorded original and accepted odds, terms version and consent evidence. Never change stake, currency or selection. Measure each server request separately from user decision time.
7. Use a 10% maximum decrease **as a test fixture only**. Compare exact decimal odds without rounding the percentage. With valid opt-in and original odds 2.00, allow 1.80, but require confirmation for 1.79 or 1.30. The sequence 2.00 → 1.90 → 1.79 before reservation must also prompt. A missing limit cannot authorize worse odds. Assert no debit until consent, and audit the applied cap.
8. Simulate the provider granting a price but losing its response. Resolve the original attempt ID; never accept an unknown outcome or substitute a cached price. Let an unused guarantee expire after local rollback. Verify no external call occurs while wallet or market locks are held.
9. Exercise two different wallets on one market. Both placements can hold the admission lock together. A concurrent close must wait for both, then include only committed bets. Suspend and reopen the market; reject every guarantee from the old opening version.
10. In the later mixed-load test, concentrate placements on one market, not just one wallet. Measure provider latency and calls per attempt, end-to-end placement p99, expiry rate, market lock waits and time from close receipt to settlement start. Include a provider outage in availability accounting.

## Gate 04 validation · after design review

Use a small deterministic PostgreSQL fixture for correctness. Keep production capacity tests separate; do not infer throughput from the fixture.

1. Close a market with winners, losers and voids. Replay the same authenticated result. Assert one run and one outcome per accepted bet and revision. Verify accepted odds, no second stake debit on loss, one refund per void and balanced transfers per currency.
2. Stop the planner after close but before dispatch. Restart from the durable run and create all bucket jobs idempotently. Use an index on `(market_id, bucket, wallet_id, bet_id)` and advance by the last committed key, never by OFFSET.
3. Halt a worker before commit, then separately discard a successful commit response. Resume on another connection. Reconcile outcomes, ledger, balances, cursors and event IDs against an uninterrupted run.
4. Make all pending SQS jobs invisible. Assert the market is not marked complete. Force a single failing bet; unrelated buckets must continue. Any isolated retry must be durable before its cursor advances and must block completion until resolved.
5. In a separate load environment, exercise 500,000 accepted bets alongside the placement burst. Repeat with two additional 100,000-bet markets closing simultaneously. Measure each market from first receipt to 95% and 100% durable outcomes, plus placement p99. Include a worker loss, hot wallets and a correction arriving mid-run. No speculative capacity claim counts as a result.

### Option D · SQS dispatch

Use a queue test double for correctness; use managed SQS for latency measurements only after explicit approval. For a direct PostgreSQL dispatch baseline, hold data, database size, batch size, workers and connection budget constant.

- Create one job and one dispatch outbox record per bucket in the same transaction. The existing publisher sends only opaque job and run IDs, never payout instructions. Simulate a crash before sending and a lost acknowledgement after sending. Confirm eventual dispatch and no duplicate effects.
- Deliver the same pointer to two workers. In each short transaction lock the job by ID, verify its active revision and reload the cursor. Stop the first worker after 20 commits of 50 bets. The next worker resumes after bet 1,000, not from the message payload. Reject unknown jobs and test late messages from completed revisions.
- Simulate visibility expiry mid-job and a lost delete after completion. Extend visibility while making progress. Verify only PostgreSQL decides completion. Alert on stalled jobs and dead letters; redrive only unfinished jobs after diagnosis. Do not restart completed runs.
- Measure time to first batch, claims per second, idle queries, outbox lag, worker startup, throughput, lock waits, redelivery time and the two settlement deadlines. Include slow or unavailable SQS and a delayed publisher. Compare placement p99 and infrastructure cost against A.

## Gate 05 validation · confirmation window

1. Stake 100 MXN at 2.00. Verify 200 pending and no increase in available funds. Under a controlled clock, confirm early, late, twice, never and for the wrong revision. Neither a new bet nor a withdrawal may consume pending funds. Credit exactly once only when both conditions hold. Changing the configured window must not move existing deadlines.
2. Correct a pending win to loss (cancel the pending 200) or void (refund only the 100 stake). Replay the superseded confirmation. After a confirmed 200 credit and completed 200 withdrawal, correct to loss. Expect one linked exception for 200, unchanged withdrawal and no customer debit or assumed provider reimbursement. Reinstatement must reconcile the exception without paying twice.
3. Deliver revision 3 before 2, duplicate 3, then conflicting 3. Check stale rejection, deduplication, quarantine and evidence retention. No arithmetic on revision gaps unless the provider guarantees full snapshots.
4. Pause a batch holding a shared lock on the active run. The revision switch must wait. Commit or roll back the batch, mark the old run superseded and activate the new one atomically. Redeliver the old SQS job; assert no stale postings. Scan all accepted bets using each bet’s last applied outcome (zero if none). Verify coverage under the new revision and expose the interrupted run separately in metrics.
5. Race correction against release. If correction wins, stale release cannot post; if release wins, open the post-release review case. Preserve unrelated funds and withdrawal holds. Inject failure before commit and replay. Verify immutable balanced entries, wallet versions and events.
6. Measure time to outcome and to spendable credit separately. Test a release wave overlapping new settlements; report any missed deadline and overdue confirmations. Do not treat pending money as spendable.

## Gate 06 validation · balance freshness

1. Start with MXN 100. Place a 20 stake on the phone. Leave the laptop cache at 100. A second 100 stake must fail on the writer with 80 available.
2. Pause the publisher. Commit a void. An explicit wallet query starting after commit on the laptop must see 100 without any notification. A query overlapping the commit may see 80. Replay the refund event twice and assert no duplicate credit.
3. From a separate identical placement at 2.00, observe (available, pending) = (80, 40) on provisional settlement and (120, 0) on confirmed release. A notification delivered ahead of the cache must force a read at least as new as its version. Replay old events, late responses and a delayed cache fill; assert no version regression or mixed snapshots.
4. Verify wallet and currency isolation, stale or forged minimum versions, cache loss, and bounded writer fallback. Load-test refresh traffic separately from background polls. A failed explicit refresh must not return a stale balance as current.
5. Delay, duplicate and drop refresh hints. Reconnect and fetch the latest snapshot. Collapse a burst of hints into one refresh for the highest observed version without losing ledger entries. Measure pending, release and void propagation from their respective commits, excluding provider wait time. Compare p95/p99 against the proposed 2 s/5 s targets during concurrent market closes.

## Gate 07 validation · event delivery

1. Roll back a placement and verify no event escapes. Commit another, lose the broker acknowledgement, then retry. The event ID must remain stable. Simulate an acknowledgement for only part of a publish batch.
2. Stop the Analytics group. Deliver a pending win, release and correction to the other authorized groups. Resume Analytics from its committed offsets and compare IDs. Separately stop Kafka; confirm SQS settlement dispatch continues and the outbox drains after recovery.
3. Run competing publishers, delay wallet posting 41 and verify 42 cannot overtake its first successful append. Inject 42, 41, 42 after 40 into a consumer fixture. Recover the gap, apply both once and reconcile with the ledger. Replay with a separate group; never move live offsets, issue payouts or dispatch jobs. Deny Analytics access to wallet postings and private hints.
4. Test optional schema additions with an old reader, then dual-publish v1 and v2 of one fact. Verify one logical side effect, including after replay. Reject incompatible changes in CI.
5. Model Kafka bytes written, replicated, read and replayed separately. Measure hot partitions, consumer lag, outbox age and catch-up without starving settlement dispatch. Validate the retention window against recovery needs and cost.

## Gate 08 validation · customer authorization

Use synthetic identities, mock keys and simulated verification decisions only. Never collect images, implement KYC or connect to real accounts. Keep these tests separate from the thin PostgreSQL proof. Use explicit test thresholds, not invented production limits. Confirm destination ownership and withdrawal pause rules before implementing them.

1. Enroll phone A and laptop B. On unregistered device C present a valid session and a synced passkey but no enrolled device proof. Reject both a stake and a withdrawal before reservation. A session cannot enroll a substitute key. Revoke A and verify B still works. Reject missing or stale trust state.
2. On trusted B require fresh user verification for each new web stake and withdrawal, even immediately after login. Reject wrong origin, missing user verification, changed owner, amount, currency, selection, destination version or expired approval. Changing odds outside the approved range must prompt again; inside it the user still must have approved the stake. No locks or price grants while awaiting the user.
3. On both devices submit two distinct routine withdrawals to the same destination. Even after a recent login, require fresh reauthentication for each. One approval cannot authorize the second. With liveness offline, routine withdrawals still require reauthentication but make no face-check call. With reauthentication offline, neither can create a hold or payout.
4. Require both face match and liveness for new device enrollment, recovery, adding or changing a destination, and suspicious or high-value withdrawals. Test each trigger separately, including a suspicious low amount. Reject missing risk classification, mismatched subject, wrong purpose, expiry, timeout or either check failing. A valid face result alone cannot authorize funds. Inspect storage, events and logs for biometrics or credentials.
5. Race revocation against approval use. Revocation first blocks the spend; a committed stake first remains valid. Race two submissions and retry after losing the reply. Assert one approval use, one transfer and one bet or payout ID. Freeze before payout dispatch and verify no send. On an ambiguous transfer keep the hold and reconcile.
6. Reject a single-operator bypass. During an identity outage, unrelated settlement, refunds and authenticated deposit confirmations must continue. Verify server-side timing and live availability with device checks at 12k placements/s. Report human time, dependency errors, false rejection and review load separately.

## Gate 08C validation · deposit confirmation

Use synthetic payment intents and signed fixtures, not a gateway implementation. For [Option A](../docs/decisions/08-withdrawal-security.md), fail the test if a provider status lookup occurs. Keep these scenarios separate from the thin placement proof.

1. Start with MXN 100. Deliver concurrent valid confirmations with different delivery IDs for one MXN 500 transfer. Lose the acknowledgement and retry. Expect MXN 600, one transfer, one wallet version increment and one posting event. Repeat with an injected rollback before commit; only the retry may credit.
2. Reject invalid signatures and stale deliveries. Check pending then success, fresh redelivery of an older payment, wrong merchant, changed amount, currency or owner, one reference with two transfer IDs and one transfer ID with two references. Conflicts must never produce an extra credit. Preserve evidence without sensitive payloads.
3. Pause cache and event publishing. A new MXN 500 stake after the deposit commits must succeed against the writer with valid odds, leaving MXN 100. Measure receipt-to-spendability independently of provider delivery and display delay. Do not hold odds while awaiting funds.
4. In separate runs discover the accepted confirmation was incorrect after (a) an accepted stake and (b) a completed cash-out. Preserve both histories and open one linked exception per disputed transfer. No negative balance, silent clawback, duplicate payout or automatic cancellation. Check escalation and provider-specific suspension.

## Gate 08D/E validation · ledger and staff access

Use disposable PostgreSQL roles, simulated staff identities and synthetic records only. Keep this drill separate from the thin concurrency proof.

1. Exercise API, settlement, publisher and staff roles separately. Check effective permissions, including inherited roles. Deny ledger updates, deletes, truncation, ownership, grant changes and schema changes. Deny manual staff postings, publisher transfers and unauthorized topic access. Check that valid operations still update the balance projection.
2. Restore a synthetic five-year history in isolation: six months in PostgreSQL plus 54 in S3 Standard. Correct an archived posting by linked adjustment. Compare full replay with checkpoint plus later postings and known available, pending and held totals by wallet and currency. Retry the original transaction: no second posting. Document the privileged-owner risk before archival.
3. With only one authorized responder, pause new withdrawal dispatches and isolate the affected provider. Verify no database elevation, funds movement or effect on unrelated services. The pause survives restarts and session expiry. Reconcile a payout already in flight by its original ID; never assume cancellation or release its hold.
4. Deny a single responder permission to resume, release frozen funds, post a correction or change privileges. Reject self-approval, altered scope, expired grants and reused approvals. Require a different authorized approver. Verify normal payout checks still run after resumption. Terminate open sessions on expiry or revocation. Check the independent audit trail for actor, scope, reason, approver where required, time and outcome.
5. Interrupt export, omit a configured replica, alter a checksum and introduce a sequence gap in separate runs. Each must block retirement and leave the previous cutoff readable. Repeat after publishing a verified manifest but before retiring the partition: no gaps or double counting. Check locked version IDs, restricted access, restore, legal holds and five-year expiry from posting, not export. Verify that an open hold survives archival.

## Gate 09 validation · live placement availability

Test the rolling 28-day ratio against a simulated clock. Measure correct business responses divided by eligible live placement requests at ingress. Accepted bets, valid declines and price changes count as served. Count timeouts, dependency errors and overload rejections as failures even if a later retry succeeds. Exclude malformed requests and internal retries. Track p99 server latency separately. Use external probes to expose outages before ingress.

1. Give one event 1,000 failures in 1,000,000 eligible requests and the others 9,000,000 flawless requests. Verify an alert for the 99.90% event while the combined 99.99% passes. Sum counts, never average percentages. Move the clock past day 28 and verify expired requests leave both counts. Non-live traffic must not dilute failures.
2. Inject an outage during a goal burst and then during quiet play. Compare impact by request volume. Report event counts alongside rates, including low-volume events. Never label a window with no observations as 100% available.

## Operational validation · separate from the Go proof

Review the [capacity and recovery plan](../docs/operations.md) before implementation. Use synthetic traffic; do not provision paid resources. Mark estimates, untested dependencies and measured results separately.

1. Replay quiet, sustained and 60-second burst traffic with 400k concurrent users, skewed markets, simultaneous closes and a release wave. Vary explicit refresh share and cache misses. Test provider quotas independently. Record first saturation signal, server p99, technical failures and per-market deadlines. Repeat at 10× in a capacity model before any authorized load test.
2. In a recovery drill lose the writer during a commit and during settlement. Resolve ambiguous bets by the original key, retry across month-end, resume from committed cursors and verify ledger conservation, one outcome per bet/revision and no duplicate payout. Measure client-visible disruption including connection recovery.
3. Drill a temporary regional outage under [Option C](../docs/operations.md#failure-and-recovery) separately from corruption recovery. Stop financial writes and external effects, isolate the former writer, then time compute startup, dependency rebuild, verification and safe reopening. Verify archive manifests, wallet sequences, bets, outbox, market versions and pauses. Compare recovered commit history and provider records before replay. Block reopening on missing evidence. Rerun recovery: no duplicate deposit, payout or external dispatch.
4. Reprice months 6 and 60 with regional rate cards and actual usage. Vary retained bytes per bet, online keys, export overlap, S3 scans, replication, live traffic hours, event fan-out, cache hits and egress. Measure billed Aurora space after retiring partitions.
5. Exercise scheduled pre-scaling and an unexpected surge. Verify independent scaling stays inside the shared connection budget during rollout. Step HTTP traffic through 5%, 25% and 100%; ramp workers by count. Inject a canary failure. Stop promotion and verify rollback preserves transfers, approvals and job progress.

## Future work — permanent Region loss

Outside the challenge. Revisit what evidence survives permanent loss of the primary before replication. Compare a payment independently recorded by its provider with an acknowledged bet missing from both the surviving ledger and outbox. An odds grant alone cannot distinguish a committed bet from a rollback.

## Future work — Glacier

Deferred. Keep S3 Standard; do not configure a Glacier transition. After measuring historical query frequency, compare S3 Glacier Instant Retrieval against Standard, including transition requests, retrieval fees, object sizes and the [90-day minimum](https://aws.amazon.com/s3/pricing/). Test an audit query and full rebuild against the same locked synthetic versions. Require approved access times, unchanged retention and lower total cost before switching.

## Future work — deposit assurance

Deferred, not an asynchronous approval stage. Before launch, confirm the creditable event, signed fields, stable references, retry contract and responsibility for mistaken confirmations with Payments, Risk and Finance. If those conditions fail, block rollout for that provider.

1. Prototype an independently authenticated, read-only payment status check for every deposit **before** making money available. Reuse the same transfer key. No network call inside a wallet transaction. On timeout or disagreement keep the deposit uncredited, never fall back to trusting the original message.
2. Simulate a false success, unavailable or lagging status API, and peak top-ups during a market change. Compare denied false credits, p95/p99 time to spendable funds, failed top-ups and repricing against Option A. A wrong answer shared by both provider channels remains a risk.
3. Review results with Product, Payments and Risk. Define acceptable delay, exposure and outage behavior before changing policy. Post-credit detection cannot protect money already staked or withdrawn.

## Future work — workload rollback

Deferred mitigation for [ADR 01](../docs/decisions/01-transaction-boundary.md). Keep one image per release and one target version. Do not enable independent rollback until this drill passes:

1. Add per-pool rollout stages and a compatibility gate for current and previous images. Expand schemas before rollout; test both versions against new rows, pending jobs, replay keys, event formats and financial rules. Retire old contracts only after the rollback window.
2. Deploy a new API withdrawal restriction alongside a settlement change. Inject a settlement failure. Revert only settlement, keeping API and publisher current. Verify the restriction still holds, in-flight work resumes and each bet has exactly the intended ledger effects.
3. Block rollback if the older image misinterprets any new state or weakens a financial control. Pause affected work and deploy a forward fix. Alert on version divergence and restore a single target version. Never reverse committed transfers by reverting application code.

## Future work — shared writer capacity

Deferred, not part of the Go correctness proof. Do not provision infrastructure or implement sharding now.

1. Baseline placement alone, then overlap a 60-second burst of 12,000 placements/s and ~240,000 balance reads/s with one 500,000-bet market closing. Include skewed wallets. Compare pool wait, lock wait, writer CPU, I/O, commit latency and settlement progress. Count rejected or timed-out requests, not just successful latency.
2. Require placement p99 <400 ms, 475,000 settlements by 60 seconds and all by 300 seconds. Compare bounded settlement concurrency and read offload against baseline. Never authorize a spend from a replica or cache. Diagnose a single hot wallet separately: distributing wallets cannot parallelize that wallet's debits.
3. Only if the writer remains the measured limit, prototype independent PostgreSQL writers routed by wallet. Keep the wallet, bets, ledger legs (including local clearing accounts), replay keys and event intents together. Document market-close fencing and settlement fan-out across shards before adoption.
4. Re-run the same load. Fail a shard during settlement, retry requests during migration and verify no double postings, missed bets or imbalanced transfers. Require a tested routing rollback and compare cost and on-call burden before recommending a rollout.

## Production review prompt

Challenge the chosen design against the [AWS Well-Architected pillars](https://docs.aws.amazon.com/wellarchitected/latest/userguide/waf.html). For each risk name the control, how to test it, what remains exposed and the operator response.

- Security: distinguish [phishing-resistant authentication](https://pages.nist.gov/800-63-4/sp800-63b.html) from [transaction authorization](https://cheatsheetseries.owasp.org/cheatsheets/Transaction_Authorization_Cheat_Sheet.html). Test a stolen session, replaced beneficiary, recovery downgrade, replayed approval, forged provider notification and compromised staff account. Use only test identities. Do not log credentials, personal data or bank details.
- Reliability and operations: replay results and provider confirmations; restore from backup and reconcile before reopening writes. Include rollback criteria, on-call signals and a containment action that preserves audit records.
- Performance, cost and sustainability: model concurrent placement, reads and settlement. Separate measured capacity from targets. Identify the first saturation signal at 10×, price the monthly workload and explain how to remove idle capacity safely.

Never edit `ai/notes.md`, synthesize transcripts, use real money or provision paid services.
