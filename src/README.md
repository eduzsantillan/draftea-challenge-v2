# Wallet spend validation

From the repository root, with Go 1.25+, a race-enabled toolchain, OpenSSL and a running local Docker engine:

```sh
./src/test.sh -v
```

The [runner](test.sh) starts `postgres:16-alpine` with a random password and loopback port, prints the server version, runs `go test -race -count=10 -v ./...` and removes the container on exit. No existing database is needed. To inspect one case, append e.g. `-run '^TestMarketClose$'`.

The [fixture](fixture_test.go) seeds each wallet with a recorded MXN 100 transfer. It uses separate PostgreSQL sessions and checks `pg_blocking_pids` before releasing a lock. A timeout fails the test; it cannot count as a decline. The [cases](spend_test.go) exercise the [spend transaction](spend.go) at Read Committed. Amounts below are MXN; storage uses centavos.

## Results

2026-12-14 · Go 1.25.6 · PostgreSQL 16.11 in Docker · **14/14 cases passed in all 10 repetitions** (140 passes, no skips or race reports). Go reported 32.820 s for the package, including deliberate waits for grant expiry. This is not a latency benchmark.

| # | Case | Observed outcome |
|---|---|---|
| 1 | Two 80 stakes | One accepted, one stored decline, 20 available. |
| 2 | Two 40 stakes | Both accepted, 20 available. |
| 3 | 80 stake vs. 80 withdrawal hold | Either can win; only one posts in each order. |
| 4 | Concurrent duplicate | Same response and bet ID, one 40 debit despite funds for two. |
| 5 | Lost response | After close and grant expiry, retry returned the original bet, 60 available. |
| 6 | Same key, changed amount | Rejected; the original 40 debit stood alone. |
| 7 | Failure saving the response | PostgreSQL rejected the final update. No claim, bet, debit or event survived. |
| 8 | Retry after rollback | Same request succeeded once; replay returned the same result. |
| 9 | Different wallets | B committed while a second spend on A waited. A's waiter declined after commit and succeeded after rollback. |
| 10 | Market close | Close first blocked admission. Placement first delayed close; the next scan saw only committed bets. Reopening rejected the old grant. |
| 11 | Expiry while waiting | Grant expired during the wallet lock wait; provisional debit rolled back. |
| 12 | Invalid input or account | Zero, negative, USD and missing owner rejected. Unknown or frozen wallet declined. No money moved. |
| 13 | Ledger rebuild | 45 available + 40 staked + 15 held matched the initial 100. Wallet sequence matched the ledger. |
| 14 | Outbox | Four distinct facts for a stake, three for a hold. None added by rollback, decline or replay. |

**Scope:** Synthetic, already-authorized requests only. The lost reply is discarded after commit, not a real network failure. The failure is a database constraint violation, not a server crash. A withdrawal stops at a hold; events stop at the outbox. This does not test real provider guarantees, authentication, delivery, settlement processing, failover or production throughput.
