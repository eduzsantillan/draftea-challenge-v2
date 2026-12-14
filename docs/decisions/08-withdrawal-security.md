# 08 · Who can move money or change its history?

**Accepted · Customer approval, deposits, audit retention and staff access.**

### Customer instructions

**Device trust.** Require an enrolled, unrevoked key on mobile and web. A cookie, fingerprint or [syncable passkey](https://www.w3.org/TR/webauthn-3/#sctn-credential-backup) alone cannot prove which device is requesting payment.

**Reauthenticate every withdrawal and web stake**, even after login. Use [WebAuthn](https://pages.nist.gov/800-63-4/sp800-63b.html) on the web. Show terms and [bind approval](https://cheatsheetseries.owasp.org/cheatsheets/Transaction_Authorization_Cheat_Sheet.html) to one action. A compromised screen can still deceive.

**Liveness · B.** Require face matching against prior KYC with liveness for enrollment, recovery, destination changes and suspicious or high-value withdrawals. Block on failure; no SMS-only or support bypass. Checking every withdrawal (A) makes all payouts depend on camera and vendor availability. Revisit on missed fraud or excessive false rejections.

**Open:** customer-owned destinations only? Withdrawal pause and review after recovery or destination changes?

### Deposits

**Choose A.** Live odds change during top-ups. Credit once upon [signed provider success](../data-and-events.md#deposit-confirmation), spendable at commit. No second call or provisional credit.

**Tradeoff.** A [lookup before each credit](https://cheatsheetseries.owasp.org/cheatsheets/Third_Party_Payment_Gateway_Integration_Cheat_Sheet.html) (B) can catch a false confirmation but adds delay and outage risk. Selective checks (C) add rules yet share A's exposure: a wrong confirmation or compromised signing key can fund a bet or withdrawal before discovery. Deduplication cannot prevent a false first credit.

Agree loss ownership before launch. If provider guarantees or risk acceptance fail, [test independent verification before credit](../../specs/implementation.md#future-work--deposit-assurance). Never assume funds are recoverable.

### Five-year audit

**08D · Accepted.** Keep [append-only postings](../data-and-events.md#ledger-history) in PostgreSQL for six months, then S3 Standard for the remaining 54. PostgreSQL alone simplifies investigations but costs more at [five-year volume](../operations.md#monthly-estimate). Accept slower historical queries and verified exports. Corrections add entries.

**Limit.** [Object Lock](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html) protects archived versions, not reads or the first six months. A compromised [database owner](https://www.postgresql.org/docs/current/ddl-priv.html) can defeat permissions. If admin-proof retention starts at posting, require earlier independent capture. [Glacier is deferred](../../specs/implementation.md#future-work--glacier).

### Staff access

**08E · Choose B.** [Just-in-time access](../operations.md#production-access) limits what a stolen account can do. Permanent roles (A) respond faster. One on-call engineer can pause withdrawals or isolate a provider immediately. Resuming, releasing frozen funds, corrections and permission changes require independent approval. Review approval delays after incidents. No one may rewrite ledger history.
