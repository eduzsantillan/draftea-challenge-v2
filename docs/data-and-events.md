# Data and events

## Customer approval

For a new stake or withdrawal, verify a short-lived, single-use challenge bound to the authenticated owner, enrolled device key, action, intent ID, amount, currency and exact terms. Include the selection, market, odds and authorized price range, or the payout destination ID and version. Show terms before approval, masking destination details. Changed terms outside consent require new approval.

Require fresh reauthentication for every withdrawal on either platform and every web stake. Evaluate [additional verification](decisions/08-withdrawal-security.md) server-side under a versioned policy. Unknown risk is not low risk. Approval of a destination change cannot authorize a withdrawal.

Verify the issuer, signature, audience, purpose, challenge and expiry of Identity's decision, including any required face and liveness result. Never accept a client verdict. Identity must publish revocations to Wallet. On the writer, lock the local device grant by owner and key reference against revocation. Require a matching active version and recheck expiry after lock waits. Block on unknown or stale trust state. Revocation takes effect locally at commit; measure propagation delay.

Consume a unique approval ID with the request result in the same transaction. Retain only opaque evidence references, policy version, decision and time for audit, never biometric material or reusable credentials.

An identical committed retry returns the owner's stored result; it cannot start a new payment. For withdrawals commit the reservation, ledger transfer and one payout ID together. Recheck restrictions before dispatch. On an unknown outcome retain the hold and reconcile by payout ID, never create a second payout.

## Deposit confirmation

Verify the provider signature over the original message and check delivery freshness. Accept only the agreed success type. Match merchant, deposit reference, customer, positive minor amount and currency to a trusted payment intent. Resolve the wallet from that intent, never from a redirect or arbitrary account ID. Pending or authorized-only messages cannot credit or consume the success key.

Claim a unique `(provider, merchant, transfer_id)` and single-use deposit reference, not the delivery ID. In one transaction retain the verified terms and evidence digest, append the clearing-to-available transfer, increment balance and wallet sequence, and write the outbox records. A rollback leaves no claim. On redelivery compare business fields, not signatures or timestamps. Acknowledge an identical committed transfer without posting. Isolate conflicting references or terms for review; never overwrite a credit.

## Ledger history

**One five-year ledger.** Store transfer ID, debit and credit accounts, minor amount, currency, reason, source reference, posting time and wallet sequence. Corrections always append a transfer linked to the original ID, even after archival.

**Six months online.** [Partition](https://www.postgresql.org/docs/current/ddl-partitioning.html) PostgreSQL by posting month; index wallet, currency and sequence. Keep current balances, open bets, holds and disputes online. Claim unique business and replay keys outside monthly partitions in the posting transaction. Archiving must never allow an old request to spend again.

**Remaining 54 months.** [Export](architecture.md#financial-archive) sealed months as Parquet by month and wallet bucket to S3 Standard. Apply Object Lock compliance mode to data and versioned manifests through five years from the latest posting in each file; respect legal holds. Verify each configured copy against source hashes, counts, currency totals and contiguous wallet sequences. Test recovery before cutover.

Atomically publish the verified manifest reference and per-wallet/currency cutoff (sequence, available, pending, held). On failure retain the prior cutoff and source. Rebuild from checkpoint plus later postings. For full audit replay archived entries through the cutoff, then newer online entries exactly once. Preserve a verified opening balance and sequence before any history expires.

Only posting workflows append. No manual staff credits. Deny staff and applications ledger updates, deletes, truncation, DDL, grants and ownership. Reserve owner access for reviewed migrations and independently approved retirement of verified partitions. These restrictions cannot stop a compromised owner. Projections, job cursors and outbox state remain mutable.

## Wallet spend contract

[ADR 02](decisions/02-money-integrity.md) uses one wallet row per `(owner_id, currency)`, enforced by a unique key. A nonnegative `bigint` balance holds available minor units; enforce `CHECK (available_minor >= 0)` and `NOT NULL`. Derive the owner from the authenticated principal. Validate amount and currency before opening the transaction.

For a stake or withdrawal hold, execute this statement on the writer, inside the caller's Read Committed transaction after claiming the request key:

```sql
UPDATE wallets
   SET available_minor = available_minor - $3,
       wallet_seq = wallet_seq + 1
 WHERE owner_id = $1 AND currency = $2
   AND status = 'ACTIVE' AND $3 > 0 AND available_minor >= $3
RETURNING available_minor, wallet_seq;
```

- **One row:** record the transfer, bet or hold, replay response and event intent before committing. A later failure rolls back the entire change.
- **Zero rows:** no funds moved. Record a generic spend decline for replay, not a guessed reason. Never authorize from a cached balance.
- **Error or uncertain commit:** do not record a business decline. Roll back if possible and resolve with the same request key; never retry as a fresh spend.

## Balance visibility

For each visible change, update the wallet projection and sequence, append the transfer and record a private `WalletBalanceChanged` outbox event in one commit. A void refunds the stake to available. A provisional win increases pending only. Release moves the return from pending to available in a single new version. No balance change means no additional credit.

**Read paths ([ADR 06](decisions/06-balance-reads.md)).** An explicit wallet open or refresh queries the writer directly, not the ledger history. A [Read Committed snapshot](https://www.postgresql.org/docs/current/transaction-iso.html#XACT-READ-COMMITTED) includes credits committed before the query began. Background reads can use a bounded-age cached snapshot. Never combine amounts from different versions.

The [outbox](https://docs.aws.amazon.com/prescriptive-guidance/latest/cloud-design-patterns/transactional-outbox.html) feeds the cache asynchronously. Replace snapshots atomically only with newer versions; do not reset freshness based on delayed delivery. A settlement notification can carry a trusted wallet-scoped version, not a payout instruction. Use it as a minimum for follow-up reads, falling back to the writer if necessary. Discard late responses older than the session’s displayed version. Never trust a client-supplied wallet ID or arbitrary version to force database reads.

Notifications receives a scoped refresh hint, not the private balance snapshot. Target only authorized sessions. Combine bursts for the same wallet and currency by keeping the highest sequence. Reconnects and missed hints trigger a snapshot refresh; notification delivery never gates a payment.

## Market admission

**[Price and admission](decisions/03-odds-and-closure.md).** Replay completed attempts before repricing. Otherwise request both guarantees with a stable attempt ID and the authorized terms. Require one atomic provider response:

- `PRICE_CHANGED` with a replacement offer, `SUSPENDED` or `CLOSED`: no spend.
- `RESERVED` with an authenticated admission grant, reservation ID, issue time, expiry, intent, market and opening version, selection, stake, currency and exact odds. Bind the intent to the authenticated owner. Verify the terms and any standing consent server-side. An unused grant expires without a financial effect.

A timeout is not approval. Resolve the same attempt ID, not a fresh reservation. A user confirmation is a new attempt on the original intent. Enforce unique accepted intent and provider reservation IDs. Replay the winning response on duplicate delivery, never debit again.

**Provider cutoff (assumption).** A suspension stops new grants but does not revoke existing ones before expiry. Persist the grant reference, issue time and expiry. A price guarantee alone is insufficient.

**Local boundary.** Maintain `market_gate(market_id PK, state, opening_version)` on the writer. Reopening after suspension increments the version; price ticks never touch this row. After the guarded wallet update and before committing any bet, run:

```sql
SELECT state, opening_version FROM market_gate
 WHERE market_id = $1 FOR SHARE;
-- Separate statement after any lock wait:
SELECT clock_timestamp() AS admitted_at;
```

Require a matching open version and a guarantee valid at admission, allowing for clock uncertainty. Roll back the provisional debit on any failure. Store the admission time, original and accepted odds, reservation ID, consent source, timestamp, cap and terms version with the bet. This assumes admission time, **not commit time**, is contractual.

**Close.** Update that row to `CLOSED` and durably schedule settlement in the same transaction. Do not touch wallets in this transaction. Enumerate bets only after commit. Suspension also blocks admission but does not settle bets. A result correction never reopens the market.

PostgreSQL: [lock conflicts](https://www.postgresql.org/docs/current/explicit-locking.html#LOCKING-ROWS) · [wall time vs transaction time](https://www.postgresql.org/docs/current/functions-datetime.html#FUNCTIONS-DATETIME-CURRENT).

## Settlement state

| Record | Key and access |
|---|---|
| Result snapshot | Unique provider, market and revision. Retain authenticated payload digest and receipt time. |
| Settlement run | Unique market and revision. At most one active run per market. Scan unplanned runs after restart. |
| Job | Unique run and bucket. Store status, last committed wallet/bet key and completed count. Lock by job ID per batch. |
| Accepted bet | Index `(market_id, bucket, wallet_id, bet_id)`. Persist a stable wallet bucket at placement. Resume strictly after the cursor, never by offset. |
| Settlement outcome | Unique `(bet_id, revision)`. Record gross entitlement, prior outcome and transfer references. Include zero adjustments in coverage. |

The internal SQS command contains only `{run_id, job_id}`. Workers verify the association and active revision in PostgreSQL, never taking monetary instructions from the message. Only a newly inserted outcome triggers initial postings in that transaction. Require the full planned job set, all done, and no accepted bet without its outcome before declaring outcome processing complete. This does not imply winnings were released.

## Confirmation and corrections

For a win, record the gross return in a separate pending account. Persist `pending_at`, window policy version and `release_not_before = pending_at + W`. A later configuration change does not move existing deadlines. Display pending separately; the spend guard never includes it.

Store authenticated confirmation by provider, market and revision, including evidence ID and receipt time. An early confirmation waits for the deadline; a late one makes the current revision eligible. Index outstanding claims by eligibility time. Settlement workers recheck both conditions and the active revision under lock. Commit a unique release per bet/revision, pending-to-available transfer, wallet sequence and event intent together. A duplicate cannot credit twice.

**Revision handling (working rules).** Deduplicate identical snapshots, retain older ones without applying them and quarantine conflicting equal revisions. Serialize the revision switch against posting batches and releases. Re-evaluate every bet, including already settled bets. Cancel unreleased, superseded amounts with linked entries. Before a new credit, reconcile prior releases: a repeated win must not pay twice.

If a correction reduces an already released amount, record the difference as an exception keyed by bet and correction revision. Link later revisions to the same exposure. Do not alter customer funds or recognize provider recovery without an approved disposition. Record any authorized resolution through new balanced entries.

## Downstream contract

Every fact carries `event_id` (stable through retries and replay), `type`, `schema_version`, `occurred_at` (UTC), `stream_id`, `seq`, `correlation_id` and `data`. IDs are opaque; use integer minor units plus currency and decimal strings for odds. Never include identity documents, credentials or bank details.

| Fact | Data fields | Intended subscribers |
|---|---|---|
| BetAccepted | bet_id, market_id, selection_id, stake_minor, currency, odds, player_ref | Bonuses, Risk, Analytics, Reporting |
| BetOutcomeRecorded | bet_id, revision, outcome, entitlement_minor, currency, credit_state, prior_revision | Same four. A pending win is not a release. |
| WinningsReleased | bet_id, revision, amount_minor, currency, transfer_id | Same four. Emitted only on release commit. |
| WalletPostingRecorded | wallet_ref, transfer_id, reason, currency, available_delta, pending_delta, held_delta, source_ref | Restricted: Risk and Reporting. Includes deposits, holds, payouts, refunds and releases. |
| WalletRefreshRequested | private recipient_ref, currency, wallet_seq | Notifications only. No balance or payment instructions. |

**Routing.** Kafka topics: `bet.lifecycle.v1` keyed by bet ID (first three facts), `wallet.postings.v1` by wallet and currency, and `wallet.hints.v1` by private recipient and currency. Restrict topics and group access to the listed teams. Keep internal cache snapshots and SQS job pointers off these topics.

**At least once.** Lease only the oldest unpublished record per stream and destination. Publish outside the database transaction with [idempotent production and all in-sync acknowledgements](https://kafka.apache.org/41/configuration/producer-configs/). Advance only after acknowledgement. A crash before recording success can duplicate an event. Consumers deduplicate by event ID with their effect before committing offsets.

**Ordering and replay.** [Kafka orders each partition](https://kafka.apache.org/41/getting-started/introduction/), not different streams. Use per-bet or wallet/currency sequences, not result revisions or timestamps. Pause on unexplained gaps; only hints can skip to the latest version. Replay retained records in a separate authorized group without live side effects. Reconcile older financial gaps against immutable postings. Never replay to SQS.

**Evolution.** Add optional fields with defaults within a major version. Breaking changes use a new version and a bounded dual-publication period. Preserve the logical event ID and sequence across encodings. Test old and new readers before migration; retire only after subscriber sign-off.
