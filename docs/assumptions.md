# Assumptions to confirm

| Gap or conflict | Working rule | Question for Draftea |
|---|---|---|
| Trusted devices | Enrolled only. Reauthenticate every withdrawal and web stake. | Which devices support revocable device-bound keys? |
| Prior KYC | External [face and liveness checks](decisions/08-withdrawal-security.md). No biometrics in Wallet. | What thresholds, consent, retention and accessible alternatives apply? |
| Odds move | Explain 2.00 → 1.30 and return. Reserve with consent before debit. | How long is the price protected? |
| Auto-accept | Revocable opt-in, risk disclosure and versioned terms. Reconfirm beyond cap from original odds. | Where permitted? Who sets the cap? |
| Suspension | Grants survive to expiry. Require same open market version. | Does admission cover a later commit? |
| Deposits | Signed success credits once per known transfer. No status call. | Which event and stable ID? Who covers false credits already spent? |
| Payout timeout | Keep funds held. Resolve by payout ID. | Are retries safe and status queries available? |
| Result order | Full, increasing revisions. Isolate conflicts at equal revision. | Snapshots or deltas? |
| Win release | Configurable wait plus provider confirmation of that revision. | What window, signal and escalation deadline? |
| Correction after cash-out | Seek provider coverage. No automatic debit. | Who bears the loss under contract? |
| Payout rules | Singles. Decimal odds include stake. Round half up to minor units once per bet. No FX. | What caps, rounding and second-currency rules apply? |
| Balance views | Writer on refresh or spend. Private hints via existing Notifications. | What lag is acceptable? Can it isolate authenticated sessions? |
| Placement availability | 99.95% of live requests, rolling 28 days. Per-event alerts. | What defines a live window? Is any match guaranteed separately? |
| Settlement SLA | Measure outcomes and available credits from valid result receipt. | Does pending count? How many bets close together? |
| Audit vs privacy | From posting: 6 months PostgreSQL + 54 S3 Standard. | Admin-proof from day one? Which Regions, holds and erasure rules? |
| Regional outage | Assume all commits remain recoverable. [Permanent loss before replication is deferred](operations.md#failure-and-recovery). | Must every commit survive permanent Region loss? |
