# Draftea · Wallet and bet settlement

An accepted bet and its debit must commit together, even if the client never gets the reply. If we [cannot verify financial history](docs/operations.md#failure-and-recovery), we stop moving money rather than risk a second debit or payout.

For a team of six, I’d ship [one Go application](docs/architecture.md) and scale the API, settlement workers and event publisher separately. They share one Aurora PostgreSQL writer so accepting a bet needs no distributed transaction.

## Five decisions

1. **[Authorize each spend](docs/decisions/08-withdrawal-security.md) and [commit it atomically](docs/decisions/02-money-integrity.md).** Require a trusted device and approval tied to the exact transaction. Add face matching and liveness checks for suspicious or high-value withdrawals. Bets and withdrawal holds share one conditional debit. Commit the bet or hold, balanced ledger transfer, response and outbox together. Return the saved response on retry; reject changed terms under the same key.
2. **[Reserve odds before locking funds.](docs/decisions/03-odds-and-closure.md)** Ask for confirmation if the price moves outside the approved range. After locking the wallet and taking a shared market lock, check that the same market version is open and the grant is still valid. Closure waits for admitted bets to commit or roll back.
3. **[Resume settlement from PostgreSQL.](docs/decisions/04-settlement.md)** SQS carries job IDs, not payment instructions. Workers commit up to 50 outcomes with their financial effects and cursor. After a crash, the next worker resumes from the last committed key.
4. **[Keep winnings pending until confirmed.](docs/decisions/05-corrections.md)** Release only after the waiting period and confirmation of the active result revision. A correction after payout opens a review rather than silently debiting the customer.
5. **[Publish committed facts at least once.](docs/data-and-events.md#downstream-contract)** The publisher retries from the outbox. Each team can replay Kafka independently and must deduplicate by event ID. Ordering applies per bet or wallet, not globally.

## Three biggest risks

- **Writer saturation.** A burst of 12,000 bets/s can overlap a 500,000-bet settlement. Allowing five seconds for dispatch leaves 55 seconds to commit 475,000 outcomes, or at least 8,637/s, on the same writer.
- **Provider guarantees.** If an odds grant can be revoked before expiry, the local market check cannot guarantee acceptance at the reserved price.
- **Delayed or corrected results.** Waiting protects against early corrections but delays spendable credit. A late reversal after withdrawal can still leave Draftea with a loss.

## Evidence and next steps

The [Go proof](src/README.md) passed all 14 cases ten times on PostgreSQL 16.11 with the race detector. Two concurrent MXN 80 bets against MXN 100 left MXN 20 and one bet. Run `./src/test.sh -v` with Docker. This tests local correctness, not throughput.

Next, confirm the [provider and payout assumptions](docs/assumptions.md), especially whether pending wins count as settled. Then [test the combined load](docs/operations.md#settlement-capacity) with a worker crash. Target placement p99 below 400 ms, 95% of outcomes committed within 60 seconds and all within five minutes. Measure time to spendable credit separately.
