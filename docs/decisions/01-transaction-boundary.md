# 01 · One release, independently scaled workloads

**Accepted · Round 1**

**Context.** Six engineers operate a placement API that can burst to 12,000 bets/s while a market with 500,000 bets settles. Scaling each workload and containing failures matter more than releasing each domain separately.

**Decision.** Build one Go modular monolith. Run the same image in three separate process pools: API, settlement and event publishing. Each has its own replica count, resource limits, permissions and database connection budget. Ship one coordinated release.

Betting calls Wallet in-process. One PostgreSQL transaction covers the stake, ledger entry, accepted bet, replay response and outgoing event record. Respond after commit; publish asynchronously. No internal HTTP debit or separately versioned wallet rules.

| Alternative | Benefit | Why not now |
|---|---|---|
| Run everything in each API process | Simplest deployment | A worker crash can kill placement requests; scaling the API also scales workers. |
| Release domains independently on shared PostgreSQL | Separate rollbacks | Shared Go rules can drift. Centralizing the whole placement behind HTTP adds a synchronous dependency; a debit-only call splits the commit. |
| Separate stores with reservations | Independent storage capacity | Ambiguous confirmations and stranded holds require recovery across services. |

**What we give up.** Coordinated rollback can undo an unrelated fix. Keep one target version and compatible schemas during rollout. Defer [independent emergency rollback](../../specs/implementation.md#future-work--workload-rollback) until mixed versions pass compatibility tests. Wallet and Betting share an API process. Pool separation contains worker crashes, not shared code defects, database outages or saturated storage.

**Verify and revisit.** Kill settlement workers under load: placement must continue, and restarted workers must finish without double posting. If one workload repeatedly disrupts another despite resource limits, isolate that workload further. If the writer itself saturates, [test wallet-based sharding](../../specs/implementation.md#future-work--shared-writer-capacity) rather than adding API replicas.
