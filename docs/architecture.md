# Architecture

## 1. System context

The Wallet and Betting system owns the balance, bet acceptance and settlement. Providers supply evidence, prices and results. Only a committed wallet transaction can move money.

```mermaid
flowchart LR
    User[Player] <-->|Bets and balances| Core
    Pay[Payments] <-->|Deposits and payouts| Core
    Results[Results provider] -->|Results and revisions| Core
    Staff[On-call staff] -->|Private controls| Core
    Core([Wallet and Betting]) <-->|Device approval| ID[Identity and KYC]
    Core <-->|Reserve odds| Odds[Odds provider]
    Core -->|Authorized facts| Teams["Bonuses, Risk,<br/>Analytics, Reporting"]
    Core -->|Refresh hints| Notify[Notifications]
    classDef core fill:#103f51,stroke:#103f51,color:#ffffff
    class Core core
```

The payment integration handles external transfers. Identity verifies the customer and device. Downstream teams consume [committed facts](data-and-events.md#downstream-contract), never instructions to pay.

### Runtime boundaries

[ADR 01](decisions/01-transaction-boundary.md) separates the unit of release from the unit of scaling. The same Go image starts in one mode per process. Pools do not call each other to commit a bet.

**Hosting.** Run three private ECS Fargate services across three AWS availability zones behind a load balancer for HTTP traffic. Six engineers can scale containers without operating a Kubernetes cluster. Use short-lived workload roles, TLS, encrypted storage and restricted network paths. Only the API and authenticated provider endpoints accept external requests through the edge. Staff controls use private ingress.

Use one Aurora PostgreSQL writer and a same-size failover replica in another zone. This preserves one order for wallet writes without multi-writer conflict resolution. The replica never authorizes spending. ElastiCache for Valkey absorbs background reads; managed Kafka (MSK) and SQS implement [ADR 07](decisions/07-event-delivery.md).

**[Regional recovery · C](operations.md#failure-and-recovery).** Replicate Aurora to storage only in a second Region and replicate the S3 archive separately. No standby application fleet. Stop money movement until financial history is verified. The challenge [assumes committed records remain recoverable](assumptions.md).

**Scaling and rollout.** [Pre-scale](operations.md#workload-and-capacity) for matches, then scale each pool by demand. [Canary releases](operations.md#production-access) temporarily cost more but limit exposure to faulty code. Shift HTTP traffic by weight and worker traffic by task count.

## 2. Containers

API and settlement transactions write to the same outbox. The publisher reads it after commit. Dark boxes are Go services.

```mermaid
flowchart TB
    API[API] -->|Commands and refresh| DB[(Aurora PostgreSQL)]
    Worker[Settlement] -->|Results and batches| DB
    API -->|Background reads| Cache[(Valkey)]
    DB -->|Outbox| Relay[Publisher]
    Relay -->|Newer snapshots| Cache
    Relay -->|Committed facts| Bus[Kafka]
    Relay -->|Run and job IDs| Q["SQS Standard + DLQ"]
    Q -->|Bucket delivery| Worker
    DB -->|Sealed months| Export[Monthly export]
    Export -->|Postings| Archive[(S3 archive)]
    classDef service fill:#103f51,stroke:#103f51,color:#ffffff
    classDef store fill:#e4f5ee,stroke:#14745d,color:#103f39
    class API,Worker,Relay service
    class DB,Cache,Archive store
```

| Pool | Responsibilities | Scaling signal |
|---|---|---|
| API | Balance reads, deposits, withdrawals and placement | Request rate and latency, subject to database headroom |
| Settlement | Result intake, payouts, refunds and corrections | Pending bets, queue age and deadlines, bounded by database capacity |
| Event publisher | Independent delivery lanes for SQS jobs, Kafka facts and private cache refreshes | Oldest unpublished record per destination |

### Code boundaries

Betting owns acceptance, Settlement applies results, Wallet guards spending and Ledger alone records transfers. The use case passes one transaction through module interfaces. Events adds the outbox record. Modules never commit independently or write another module’s tables.

Enforce Go `internal/` package boundaries in CI. Load only each mode’s handlers and credentials. Processes isolate crashes; packages do not.

## Access and financial history

### Staff controls

The API exposes a private [incident control](operations.md#production-access) separate from customer endpoints. Its on-call role can only restrict activity, not grant access or initiate transfers. Persist pauses on the writer and check them before dispatch. Session expiry never clears a pause. Resuming requires a second authorized person; it does not bypass normal payment checks.

### Customer authorization

For customer instructions, [ADR 08](decisions/08-withdrawal-security.md) requires proof of possession of an active key bound to the requesting device, not a client trust flag. Identity owns enrollment, revocation and reauthentication. A phone approving a login does not enroll the laptop. Reauthenticate every new withdrawal on mobile and web, plus every new web stake.

For enrollment, recovery, payout destination changes and suspicious or high-value withdrawals, an external provider compares a live capture with the KYC onboarding reference and checks for presentation attacks. Identity returns a signed decision for the specific challenge. Wallet never receives images, video or templates. Confirm [consent, retention and an accessible alternative](https://pages.nist.gov/800-63-4/sp800-63a.html) with Identity and Privacy before enabling this path. Enrollment and KYC implementation are out of scope.

Balance reads require authenticated ownership, not a payment approval. Provider-confirmed deposits, settlement and refunds use separate authenticated service paths: a lost phone must not block credits.

### Deposit confirmation

The existing payments integration supplies a trusted deposit reference and expected terms. The API verifies the provider's signed success message locally. Wallet credits [once per transfer](data-and-events.md#deposit-confirmation) in PostgreSQL and acknowledges success only after commit. No provider lookup, queue or cache refresh stands between confirmation and spendability. A subsequent bet checks the writer and current odds; a deposit does not reserve a price.

### Financial archive

One scheduled task per month, not a fourth always-on service, exports [postings older than six months](data-and-events.md#ledger-history) to encrypted S3 Standard. Run off-peak with a read-only database role and write-only archive access. An independent verifier checks the stored versions before approving partition retirement. Alert on missed exports or verification failures. Never put S3 on the spend path.

Keep identity mapping separate. Grant temporary, logged access to [Athena](https://docs.aws.amazon.com/athena/latest/ug/parquet-serde.html) for approved investigations only. Restrict both source data and query results; expire results promptly. Protect decryption keys throughout retention and test access during recovery. Require [Object Lock in both Regions](https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication-requirements.html) and verify replication before retiring the source partition.

## 3. Bet placement

Authenticate the owner and check the request key **before** calling the provider. Replay the stored response for identical terms, even after close or expiry. Reject changed terms. For new attempts, finish [customer approval](data-and-events.md#customer-approval) before reserving odds.

```mermaid
sequenceDiagram
    participant U as Client
    participant A as API
    participant P as Odds provider
    participant D as PostgreSQL
    U->>A: New intent, terms and key
    A->>P: Reserve price and admission
    break Explicit refusal
        P-->>A: Changed odds or unavailable
        A-->>U: New offer or rejection
    end
    P-->>A: Grant, version and expiry
    A->>D: BEGIN, claim key, guard wallet debit
    break No wallet row updated
        A->>D: Save decline and COMMIT
        A-->>U: Declined
    end
    A->>D: FOR SHARE, check state, version and expiry
    alt Not open, stale or expired
        A->>D: ROLLBACK debit and key
        A-->>U: Not admitted
    else Admitted
        A->>D: COMMIT bet, transfer, response and outbox
        A-->>U: Accepted at reserved odds
    end
```

A concurrent duplicate waits on the key, then rechecks terms. Retry an unknown outcome with that key. Never await consent under a lock or reservation.

Check database time **after** both lock waits. Close updates the same market row and waits for admissions, never for wallets. The [Go proof](../src/README.md) tests local locking, not the [provider guarantee](decisions/03-odds-and-closure.md).

## 4. Market settlement

For [500,000 bets](operations.md#settlement-capacity), start with 256 buckets hashed by wallet. Authenticate the result and commit the close before planning. The planner and workers share the [settlement pool](decisions/04-settlement.md).

```mermaid
sequenceDiagram
    participant R as Results
    participant S as Settlement
    participant D as PostgreSQL
    participant P as Publisher
    participant Q as SQS
    R->>S: Result revision
    S->>D: Commit close, result, run
    S-->>R: Acknowledge
    S->>D: Commit jobs + outbox
    P->>D: Claim outbox rows
    P->>Q: Run and job IDs
    P->>D: Mark confirmed sends
    Q-->>S: Deliver one bucket
    loop Up to 50 bets per transaction
        S->>D: Lock job, check revision
        S->>D: Lock wallets in key order
        S->>D: Commit batch and cursor
    end
    S->>Q: Delete only after job completion
    S->>D: Verify full coverage
    R->>S: Confirm revision
    S->>D: Store confirmation
    opt Confirmed and due
        S->>D: Release wins once
    end
```

Commit outcomes, transfers, wallet updates, outbox rows and the cursor together. Record wins as pending at accepted odds, refund voids and close losses without another debit. Require all jobs to finish and an outcome for every accepted bet. An empty queue proves neither.

Confirmation can arrive before the last batch. Store it independently and recheck the active revision and each win's deadline under lock. [ADR 05](decisions/05-corrections.md) separates outcome completion from spendable credit.

## 5. Recovery after a worker crash

Worker A finishes 20 batches of 50 bets in bucket 7. It dies after the database commits but before the job is complete. SQS knows which job to retry. Only PostgreSQL knows which bets have already been settled.

```mermaid
sequenceDiagram
    participant Q as SQS
    participant A as Worker A
    participant D as PostgreSQL
    participant B as Worker B
    Q-->>A: Run and job IDs
    A->>D: Commit batch and cursor
    D-->>A: 1,000 bets complete
    Note over A: Worker crashes
    Q-->>B: Redeliver after visibility timeout
    loop Until bucket complete
        B->>D: Lock job, check revision
        D-->>B: Last wallet and bet key
        B->>D: Read after cursor
        B->>D: Commit batch and cursor
    end
    B->>Q: Delete after durable completion
```

**Before commit.** PostgreSQL rolls back the entire batch, including the cursor. The replacement repeats that batch.

**After commit.** Resume from the stored key, not a count or message offset. A unique outcome per bet and revision gates the financial effect. Redelivery of a finished job is a no-op.

**During a correction.** A superseded job cannot continue posting. The new revision re-evaluates every bet against its last applied outcome, including those already processed by Worker A. [Correction rules](data-and-events.md#confirmation-and-corrections) preserve prior payouts and flag unresolved exposure.
