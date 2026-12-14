# Plan challenge architecture and deliverables

> We will implement this challenge. Full context brief on the folder. The way we are going to work must match the follows
>
>
>
> - We start with the configuration of the project, check the structure of the deliverables, understand the content to submit and their limits.&#x20;
> - Next we go with rounds of design and architecture, the idea here is to define the architecture of the solution, components to use, entities, patterns to use, etc. You should analize the case and start by identifying blocks and decisions gates, it's important to add for each of those,  a couple of potencial options explaining the tradeoffs, limitations and impact in the solutions. The goal of this step is having the architecture, data-and-events, operations.&#x20;
> - Next we validate our decisions by simulating it with test cases (go), for example: if we decided to use acid principles to make a transaction concurrency-safe, we need to validate it, tests must cover and support our decisions and the way we model the solution.&#x20;
> - Log what is necessary, avoid narrative were is not useful. There are deliverables where we have to submit assumptions, operations, decisions, specs and transcripts.&#x20;
> - Do not writte on ai/notes.md (just create the empty file)
> - The stack must match our propose of solution.&#x20;
> - Our solution also must cover Well architecture framework principles, specially on security were it matter the most. Our solution should be design in a way money and user's data is safe and we are cover in case of pishing or other sophisticated cyber attack.&#x20;
> - At the end review we are ok with the deliverables.

<details><summary>2 previous messages</summary>

> I read the brief. It asks for a production design and a thin proof of the riskiest decision, not a full backend. I’ll set up the repository and submission checks first, then bring the first design choices to you. I’ll keep `ai/notes.md` empty and flag it separately in the final review.
>
> How do you want to run the design rounds?
> - Pause after each round so we can challenge the choices before moving on.
> - Proceed through all rounds, mark assumptions, and give me the full draft and Go proof for review.
>
> Round 1: where should the money transaction end?
> - One Go codebase with separate API and worker processes; one PostgreSQL transaction commits the stake, bet, ledger and outbox. Simpler recovery, shared write bottleneck.
> - Separate wallet and betting services; reserve then confirm funds. Independent scaling, but timeouts require reconciliation and recovery of stranded holds.
> - Explore other boundaries before choosing.
</details>

# Phase 1 — Project configuration ✅

I've reviewed the complete challenge, initialized the Git repository, configured Go, and created the required submission structure.

The working stack is **Go, PostgreSQL and AWS**, subject to our architecture decisions.

## 1. Deliverables

| Deliverable | Hard limit | Status |
|---|---:|---|
| README.md | 1 page | Created |
| [Assumptions](./docs/assumptions.md) | 1 page | Initial draft |
| Architecture | 6 pages | Created |
| Data and events | 5 pages | Created |
| Operations | 3 pages | Created |
| Decision records | 5–8, 1 page each | 2 proposed |
| [Specs](./specs/implementation.md) | Unlimited | Initial draft |
| AI transcripts | Unlimited | Pending original exports |
| AI notes | 1 page | Empty, as requested |
| Source code | Optional | Go configured |

I've also created a [submission checklist](./specs/submission.md) and a validation script:

```bash
sh specs/check.sh
```

## 2. Design roadmap

I identified eight decision gates across three rounds.

| Round | Decisions |
|---|---|
| **1 — Financial correctness** | System boundaries, transaction isolation, ledger and concurrency |
| **2 — Betting lifecycle** | Odds consistency, market closure, settlement, corrections |
| **3 — Production architecture** | Balance reads, event delivery, security and withdrawal authorization |

Each decision will include alternatives, tradeoffs, limitations, consequences, reconsideration criteria and validation scenarios.

Security, reliability, operational excellence, performance, cost and sustainability will be evaluated throughout, rather than added at the end.

## 3. Round 1 — Financial correctness

### Decision 01: System boundaries

| Option | Advantages | Limitations |
|---|---|---|
| **A. Modular monolith** | Atomic transactions, simpler recovery, lower operational complexity | Shared database bottleneck |
| B. Microservices | Independent scaling and deployment | Distributed transactions, compensation and reconciliation complexity |

**My recommendation: A.** One Go codebase with independently scalable API and worker processes, backed by PostgreSQL.

[Read proposed ADR 01](./docs/decisions/01-transaction-boundary.md)

### Decision 02: Concurrent spending

| Option | Advantages | Limitations |
|---|---|---|
| **A. Conditional atomic updates** | Efficient concurrency control, predictable contention | Protects invariants localized to one wallet |
| B. Serializable transactions | Stronger protection for complex, multi-row invariants | Transaction retries and potentially higher latency |

**My recommendation: A**, combined with an immutable double-entry ledger, transactional balance projection and idempotency keys.

[Read proposed ADR 02](./docs/decisions/02-money-integrity.md)

### How we'll validate these decisions

Using Go against a real PostgreSQL instance:

- Two simultaneous bets exceeding the available balance.
- Concurrent duplicate requests.
- Retry after a committed transaction loses its response.
- Failure between debit and transaction completion.
- Balance reconstruction and money conservation.

These tests are specified but not implemented yet.

## Key Learnings:

1. The challenge rewards justified decisions and correctness under failure more than implementation volume.
2. Our most demanding scenario combines **12,000 placements/s, 240,000 balance reads/s and at least 7,917 settlements/s**.
3. ACID alone does not guarantee protection against overspending. The transaction design matters.

**Let's review Round 1 before committing to the architecture.** Both ADRs remain proposals, not accepted decisions.

> **How do you want to run the design rounds?**
>
> Pause after each round so we can challenge the choices before moving on.
>
> **Round 1: where should the money transaction end?**
>
> This question is not clear for me, please explain in simple terms

Absolutely. We'll pause after each round, discuss the alternatives, and only move forward once we agree.

# Round 1 — Decision 01: System boundaries

Imagine a user has **$100 MXN** and places a **$70 MXN** bet.

Two things must happen:

1. Deduct $70 from their available balance.
2. Register the bet as accepted.

The question is: **Should these two operations happen together or independently?**

## Option A — Modular monolith

We separate responsibilities in our code, but share a database.

```mermaid
flowchart TD
    A[User places bet] --> B[Betting module]
    B --> C[Wallet module]
    B --> D[(PostgreSQL)]
    C --> D
    D --> E[Single atomic transaction]
    E --> F[Balance: $30]
    E --> G[Bet: Accepted]
```

Both operations succeed or both fail.

If the application crashes after deducting the money but before registering the bet, the database rolls back the incomplete transaction.

**Advantages**
- Easier to guarantee financial correctness.
- Simpler development, testing and maintenance.
- Lower infrastructure and operational costs.
- We can still scale application instances horizontally.

**Disadvantages**
- The database becomes a shared bottleneck.
- A database outage affects multiple business capabilities.
- Requires discipline to maintain separation between modules.

## Option B — Microservices

Wallet and Betting are independent services with their own databases.

```mermaid
flowchart TD
    A[User places bet] --> B[Betting service]
    B --> C[Wallet service]
    C --> D[(Wallet DB)]
    B --> E[(Betting DB)]
```

The process becomes:

1. Betting asks Wallet to reserve $70.
2. Wallet confirms the reservation.
3. Betting registers the bet.
4. Betting asks Wallet to finalize the reservation.

**What happens if the Betting service crashes after step 2?**

The user has $70 reserved but no registered bet. We need additional mechanisms to recover the operation or release the money safely.

This is where patterns such as **Saga, compensation, idempotency and reconciliation** become relevant.

**Advantages**
- Independent scaling.
- Independent deployments.
- Greater isolation between services.

**Disadvantages**
- More failure scenarios.
- Additional network latency.
- More complex financial consistency.
- Higher operational and infrastructure costs.

## My recommendation

I would start with **Option A — Modular monolith**, considering our constraints:

| Constraint | Impact |
|---|---|
| 6 backend engineers | Minimize operational complexity |
| Money must never be lost or duplicated | Favor atomic transactions |
| Placement p99 < 400 ms | Minimize network dependencies |
| 12,000 bets/s during bursts | Database capacity must be validated |
| Infrastructure cost matters | Avoid unnecessary distributed components |

However, I would not build a traditional monolith where everything depends on everything else. I would enforce explicit business boundaries that allow future extraction into independent services.

## Key Learnings:

1. A modular monolith does not mean a single server or a single application instance.
2. Microservices move part of the consistency problem from the database into application logic.
3. We should introduce distributed complexity when we have evidence that its benefits justify its costs.

**What do you think about starting with Option A?** Is there a particular advantage of microservices or a concern about the modular monolith that you would like us to explore before making this decision?

> I like option A, however I am more fan of independant pieces of deployments and scaling. However microservices should not mean that will have 10 apps, separating the whole system in big domains- codebases that shares a database and common functionality works for me. A mix of both would work for me, we need to thinks in a solution to cover the shared bottleneck issue (log this as a future implementation)

<details><summary>1 previous message</summary>

> I’ll update ADR 01 to separate two decisions: what deploys independently and what must commit together. I’ll also log a future scaling task with a test for when the shared database actually becomes the bottleneck.
</details>

I agree. We don't need to choose between a single deployable monolith and a fully distributed microservices architecture.

What you're describing is a **coarse-grained, service-based architecture with a shared transactional database**.

Let's introduce this as **Option C — Hybrid architecture**.

## 1. Proposed architecture

I would start with three independently deployable applications.

```mermaid
flowchart TD
    GW[API Gateway]

    GW --> W[Wallet Service]
    GW --> B[Betting Service]
    RP[Results Provider] --> S[Settlement Service]

    W --> DB[(PostgreSQL)]
    B --> DB
    S --> DB

    subgraph Shared["Shared Go Libraries"]
        M[Money and Ledger]
        I[Idempotency]
        O[Observability]
    end

    W -.-> Shared
    B -.-> Shared
    S -.-> Shared
```

| Application | Responsibilities | Scaling driver |
|---|---|---|
| **Wallet** | Balances, deposits, withdrawals | Read traffic and payment volume |
| **Betting** | Bet placement, odds validation | Live events and placement bursts |
| **Settlement** | Results, payouts, refunds, corrections | Markets closing and pending settlements |

Each application would have its own deployment pipeline, container image, configuration, permissions and scaling policies.

We could maintain them in a monorepo without coupling their deployments.

## 2. How we preserve atomicity

This is the most important distinction.

**Betting does not need to make an HTTP request to Wallet to deduct money.**

Instead, it uses shared, wallet-owned functionality within its own database transaction.

```mermaid
sequenceDiagram
    participant U as User
    participant B as Betting
    participant W as Wallet Library
    participant DB as PostgreSQL

    U->>B: Place $70 bet
    B->>DB: BEGIN
    B->>W: Debit $70 using transaction
    W->>DB: Validate and deduct funds
    B->>DB: Register bet
    B->>DB: Record outgoing event
    B->>DB: COMMIT
    B-->>U: Bet accepted
```

The shared library is compiled into the application, not deployed as another service.

### Security consideration

Sharing a database must not mean sharing unrestricted permissions.

| Application | Allowed | Forbidden |
|---|---|---|
| Wallet | Authorized deposits and withdrawals | Modifying bet outcomes |
| Betting | Executing authorized stake operations | Arbitrarily crediting balances |
| Settlement | Executing valid settlement operations | Creating arbitrary deposits |

We should enforce these boundaries through database roles and restricted operations, not just application code.

## 3. Addressing the shared database bottleneck

I would introduce a progressive scaling strategy.

| Stage | Strategy | Benefit | Limitation |
|---|---|---|---|
| Initial | Connection budgets, indexes, bounded workers | Controls contention | Shared writer remains |
| Growth | Read replicas and caching | Reduces read pressure | Potential stale reads |
| Optimization | Table partitioning and archival | Improves data management and selected queries | Does not create additional writers |
| Future | Horizontal sharding by wallet | Distributes write capacity | Complex routing and cross-shard settlement |

We should **design for sharding without implementing it prematurely**.

For example, a future distribution could look like:

```mermaid
flowchart TD
    A[Applications] --> R[Wallet Routing]

    R --> S1[(Shard 1)]
    R --> S2[(Shard 2)]
    R --> S3[(Shard 3)]

    S1 --> W1[Wallets, Bets, Ledger]
    S2 --> W2[Wallets, Bets, Ledger]
    S3 --> W3[Wallets, Bets, Ledger]
```

Keeping each wallet and its associated financial records together preserves local transaction boundaries.

The tradeoff is that settling a market would require coordinating work across multiple shards.

I've recorded this as a [future implementation and capacity validation task](./specs/implementation.md#future-work--shared-writer-capacity).

## 4. Decision record

[ADR 01 — Deploy independently, accept bets atomically](./docs/decisions/01-transaction-boundary.md) has been updated.

| Decision | Status |
|---|---|
| Shared PostgreSQL database | Agreed |
| Independent deployments and scaling | Agreed |
| Shared, versioned business functionality | Agreed direction |
| Three application boundaries | Proposed |
| Horizontal sharding | Deferred |
| Concurrency control strategy | Pending |

## Key Learnings:

1. Deployment independence does not require database independence.
2. Sharing financial functionality allows us to preserve local ACID transactions.
3. Independent application scaling does not eliminate database contention.

**Before closing this decision, I would like to challenge one more thing with you.**

Do you prefer these **three applications** (Wallet, Betting and Settlement), or would you prefer **two applications** (Wallet & Betting together, and Settlement separately)?

I lean toward three because their traffic patterns, security permissions and scaling requirements are different enough to justify the separation.

> You are propusing wallet expose some functions in their own library so betting can consume it? It will require a lot of disciple in case wallet is constantly updated as Betting should update their dependency too. Why not http calls?

Yes, that was my proposal. And you've identified a significant weakness in it: **we achieve deployment independence at the infrastructure level but introduce deployment coupling at the business logic level.**

Imagine Wallet introduces a new restriction preventing frozen accounts from spending money.

- Wallet updates its library to `v1.2`.
- Betting still uses `v1.1`.
- Settlement still uses `v1.0`.

We now have potentially inconsistent financial rules running in production. I would reconsider my original recommendation.

## Why not HTTP?

HTTP itself isn't the problem. **The problem is where the database transaction begins and ends.**

Consider this implementation:

```mermaid
sequenceDiagram
    participant B as Betting
    participant W as Wallet
    participant DB as PostgreSQL

    B->>W: POST /debit ($70)
    W->>DB: BEGIN
    W->>DB: Deduct $70
    W->>DB: COMMIT
    W-->>B: 200 OK
    B->>DB: Insert bet
    Note over B,DB: Application crashes!
```

The user has lost $70, but the bet doesn't exist.

Even though both applications share PostgreSQL, they use different database connections and transactions. Betting cannot roll back Wallet's committed transaction. [Go transaction documentation](https://go.dev/doc/database/execute-transactions)

Idempotency prevents a duplicate debit, but it doesn't automatically recover the missing bet.

## Let's reconsider our options

### Option A — Shared Go library

Our original proposal.

- ✅ Single ACID transaction.
- ✅ No additional network call.
- ❌ Dependency version management.
- ❌ Risk of inconsistent business rules.
- ❌ Financial logic distributed across applications.

I would still use shared libraries for stable functionality such as money types, logging and observability, but not frequently changing financial policies.

### Option B — HTTP with reservation and confirmation

Wallet exposes operations such as:

```http
POST /reservations
POST /reservations/{id}/confirm
POST /reservations/{id}/release
```

```mermaid
sequenceDiagram
    participant B as Betting
    participant W as Wallet

    B->>W: Reserve $70
    W-->>B: reservation_id
    B->>B: Register pending bet
    B->>W: Confirm reservation
    W-->>B: Confirmed
    B->>B: Accept bet
```

If something fails, a recovery process reconciles pending operations and safely completes or releases reservations.

- ✅ Wallet owns all its business rules.
- ✅ Independent deployments.
- ✅ Clear API boundaries.
- ❌ Additional network calls.
- ❌ More intermediate states and recovery mechanisms.
- ❌ More complexity meeting our 400 ms latency target.

This is a valid architecture. I wouldn't discard it.

### Option C — PostgreSQL functions as an internal contract

Wallet owns financial operations exposed through restricted PostgreSQL functions.

Betting executes something conceptually like:

```sql
BEGIN;

SELECT wallet.reserve_stake(
    user_id,
    amount,
    bet_id
);

INSERT INTO betting.bets (...);

COMMIT;
```

If the bet insertion fails, the financial operation is rolled back too.

Wallet can update the function's internal implementation without redeploying Betting, provided its contract remains compatible.

- ✅ Single ACID transaction.
- ✅ Centralized financial rules.
- ✅ Independent application deployments.
- ✅ No additional service-to-service network call.
- ❌ Business logic partially lives in PostgreSQL.
- ❌ More database coupling.
- ❌ More complicated future database separation.

### Option D — HTTP with a single transactional owner

There is another possibility: instead of asking Wallet to debit money, Betting delegates the **entire acceptance operation** to a financial service.

```mermaid
sequenceDiagram
    participant B as Betting
    participant F as Financial Core
    participant DB as PostgreSQL

    B->>B: Validate selection and quote
    B->>F: POST /bet-acceptances
    F->>DB: BEGIN
    F->>DB: Verify admission and funds
    F->>DB: Deduct stake
    F->>DB: Register accepted bet
    F->>DB: Write ledger and outbox
    F->>DB: COMMIT
    F-->>B: Accepted
```

- ✅ Centralized business rules.
- ✅ Independent deployments.
- ✅ Single ACID transaction.
- ✅ Business logic remains in Go.
- ❌ Financial Core becomes a critical dependency.
- ❌ Financial Core must understand bet acceptance.
- ❌ Additional network latency and ambiguous responses on timeout, requiring idempotent retries.

## Comparison

| Criteria | A. Library | B. HTTP reservations | C. SQL functions | D. Financial Core |
|---|---|---|---|---|
| Single ACID transaction | Yes | No | Yes | Yes |
| Deployment independence | Partial | High | High* | High |
| Centralized financial rules | No | Yes | Yes | Yes |
| Network overhead | Low | Higher | Low | Moderate |
| Recovery complexity | Low | High | Low | Low–moderate |
| Database coupling | High | Low | High | Moderate |
| Business logic in Go | Yes | Yes | Partial | Yes |

\* Requires backward-compatible database contracts.

## My revised recommendation

I'm now leaning toward **Option D**, given your preference for independently deployable domains and frequently evolving business logic.

However, it raises another architectural question worth challenging:

**Does Betting actually need to be a separate deployment from the Financial Core if the Financial Core is responsible for accepting bets anyway?**

Perhaps our natural boundaries are:

- **Financial Core:** Wallet, ledger, deposits, withdrawals and transactional bet acceptance.
- **Betting:** Market availability, quote validation and placement orchestration.
- **Settlement:** Results ingestion, settlement orchestration and corrections.

I've recorded this discussion in [ADR 01](./docs/decisions/01-transaction-boundary.md) as an open decision.

## Key Learnings:

1. Sharing a database does not mean sharing a transaction.
2. Shared libraries are better suited to stable functionality than frequently changing financial policies.
3. HTTP and ACID are compatible when one service owns the complete transaction.

**What do you think about Options B and D?** Particularly, would you prefer Wallet to remain completely unaware of bets, or are you comfortable with a Financial Core that understands the financial lifecycle of a bet?

> If we return to a modular monolithic what would be our trade offs.

I think it's worth revisiting the modular monolith, especially after our discussion about shared libraries, HTTP calls and transaction boundaries.

We might be introducing distributed system complexity to solve a problem we don't necessarily have yet.

# Option E — Modular monolith with independent workload scaling

The distinction I want to make is that **deployment independence and scaling independence are two different things.**

We could have a single codebase, a single versioned application, and multiple independently scalable execution environments.

```mermaid
flowchart TD
    GW[API Gateway]

    subgraph APP["Modular Monolith — Go"]
        W[Wallet Module]
        B[Betting Module]
        S[Settlement Module]
        L[Ledger Module]
        E[Events Module]

        B --> W
        S --> W
        W --> L
        L --> E
    end

    GW --> B
    GW --> W
    W --> DB[(PostgreSQL)]
    B --> DB
    S --> DB
    E --> MQ[Event Broker]
```

Each module owns its business rules, interfaces and data access. Other modules interact through explicit contracts rather than accessing their internals.

## 1. How would we deploy it?

We could build a single Docker image and execute it in different modes.

```mermaid
flowchart TD
    IMG[Docker Image v1.4.0]

    IMG --> API[API Mode]
    IMG --> SET[Settlement Worker Mode]
    IMG --> EVT[Event Publisher Mode]

    API --> A1[Replica]
    API --> A2[Replica]
    API --> A3[Replica]

    SET --> S1[Replica]
    SET --> S2[Replica]

    EVT --> E1[Replica]

    A1 --> DB[(PostgreSQL)]
    A2 --> DB
    A3 --> DB
    S1 --> DB
    S2 --> DB
    E1 --> DB
```

For example, using AWS ECS:

| ECS service | Command | Scaling trigger |
|---|---|---|
| API | `./app api` | Request volume, latency, CPU |
| Settlement | `./app settlement` | Pending bets, settlement lag |
| Event publisher | `./app publisher` | Outbox backlog, oldest event age |

All three use the same application release, but they have independent replica counts, resource allocations and execution permissions.

If 500,000 bets need settlement, we can increase settlement workers without increasing API instances, subject to database capacity.

## 2. What do we gain?

### A. Simpler financial consistency

Betting can invoke Wallet within the same process and database transaction.

```go
func (s *BettingService) PlaceBet(ctx context.Context, bet Bet) error {
    return s.db.WithTransaction(ctx, func(tx Tx) error {
        if err := s.wallet.Debit(tx, bet.UserID, bet.Stake); err != nil {
            return err
        }

        if err := s.bets.Create(tx, bet); err != nil {
            return err
        }

        return s.outbox.Publish(tx, BetAccepted{BetID: bet.ID})
    })
}
```

Illustrative pseudocode, omitting validation and idempotency.

No internal HTTP calls, distributed transactions or reservation recovery workflow for placement.

### B. No independently versioned business libraries

If Wallet changes its financial rules, all modules are built against the same implementation.

We eliminate the need for Betting to manually upgrade a Wallet dependency. We still need backward-compatible migrations and safe rolling deployments because old and new application versions can temporarily coexist.

### C. Lower operational complexity

For a team of six engineers, this matters significantly.

- One build pipeline.
- One coordinated application release.
- Centralized dependency management.
- Simpler local development.
- Easier integration testing and debugging.
- Fewer internal network failure scenarios.

### D. Lower placement latency

Internal calls become function calls rather than network requests.

This gives us more of our **400 ms latency budget** for database contention, odds validation and other external dependencies.

## 3. What do we give up?

This is where we need to be honest about the tradeoffs.

| Disadvantage | Impact on our system | Mitigation |
|---|---|---|
| Coupled releases | A Wallet change requires a new application release | Automated tests, canary deployments, feature flags |
| Coupled rollbacks | Reverting a Betting change may revert unrelated Wallet changes | Small releases and backward-compatible migrations |
| Shared failure domain | A critical bug can affect multiple modules | Separate runtime pools, resource limits and failure containment |
| Shared database | Settlement can compete with placement | Connection budgets, concurrency limits, read offloading |
| Less granular scaling | Scaling the API scales both Wallet and Betting code | Separate workload pools when justified |
| Weaker process-level security boundaries | A compromised API process could reach multiple capabilities | Least-privilege runtime roles and restricted financial operations |
| Architectural erosion | Modules can become tightly coupled over time | Enforced package boundaries and architecture tests |
| Future extraction cost | Moving a module into a service requires redesigning its transaction boundaries | Explicit interfaces and data ownership from day one |

The most important disadvantages for us are **release coupling, financial security boundaries and database contention**.

## 4. How would we organize the code?

I would use a **domain-oriented modular monolith with hexagonal boundaries**.

```text
src/
├── cmd/
│   └── app/
│       └── main.go
├── internal/
│   ├── wallet/
│   │   ├── domain/
│   │   ├── application/
│   │   └── infrastructure/
│   ├── betting/
│   ├── settlement/
│   ├── ledger/
│   ├── events/
│   └── platform/
│       ├── database/
│       ├── observability/
│       └── security/
└── go.mod
```

With explicit rules:

- Betting cannot directly update wallet balances.
- Settlement cannot directly manipulate ledger entries.
- Each module owns its tables and business logic.
- Financial movements go through authorized module interfaces.
- Shared infrastructure must not contain domain-specific business rules.
- Dependencies between modules must be explicit and acyclic.

These rules should be enforced through Go package visibility, dependency checks, database permissions where applicable, and integration tests—not developer discipline alone.

## 5. Comparing our architectural alternatives

| Criteria | Modular monolith | Independent domains, shared DB | Microservices, separate DBs |
|---|---|---|---|
| Financial consistency | Excellent | Excellent with a single transaction owner | More complex |
| Independent scaling | By workload | By domain | By domain |
| Independent releases | Limited | High | High |
| Operational complexity | Low | Medium | High |
| Internal network dependency | Low | Medium | High |
| Security isolation | Moderate | Stronger | Stronger |
| Database bottleneck | Shared | Shared | Distributed by domain |
| Development velocity for six engineers | High | Medium–high | Lower initially |
| Infrastructure overhead | Low | Medium | Higher |
| Release coordination | One release | Contract compatibility | Contract compatibility |

Importantly, **moving to independently deployed services with a shared database does not solve our primary database scalability concern.**

## 6. My recommendation for this challenge

Given everything we have discussed, I would currently favor the modular monolith with independently scalable runtime pools.

The brief gives us three particularly important constraints:

- Six engineers building and operating the system.
- Zero tolerance for financial inconsistencies.
- Significant differences between placement and settlement workloads.

A modular monolith addresses the first two, while independently scalable runtime pools address much of the third.

I would reconsider extracting services when we have evidence of:

- Independent release requirements becoming a delivery bottleneck.
- A domain requiring stronger security isolation.
- A workload requiring a fundamentally different storage model.
- Resource contention that cannot be solved through workload isolation.
- Team growth that justifies independent domain ownership.

## Key Learnings:

1. A modular monolith can scale horizontally and independently by workload.
2. Microservices offer deployment autonomy, but that autonomy introduces contract management and operational costs.
3. Our financial transaction boundary is arguably more important than our deployment boundary.

---

**I think the question we need to answer now is:**

When you mentioned independent deployments, which of these concerns was your primary motivation?

- **A. Independent scaling:** Settlement should scale without affecting Wallet or Betting.
- **B. Independent releases:** We should be able to deploy a Wallet change without releasing Betting.
- **C. Failure isolation:** A production issue in one domain should not bring down the others.
- **D. All three are equally important.**

Depending on your answer, we can determine whether a modular monolith satisfies our actual requirements or whether the hybrid architecture is worth its additional complexity.

> A and C are the most important for me. Let's go with the modular monolith with independent scaling by workload. Log this decision and let's move to the next decision gate.

<details><summary>1 previous message</summary>

> I’ll mark ADR 01 accepted and update the architecture and test plan to match. The next gate is how to stop two requests from spending the same money, even when they reach different API replicas.
</details>

## ✅ Decision 01 — Accepted

**Modular monolith with independent scaling by workload.**

| Aspect | Decision |
|---|---|
| Architecture | Modular monolith |
| Deployment | Single versioned Docker image |
| Runtime | Independent API, settlement and publisher pools |
| Scaling | Horizontal, per workload |
| Failure isolation | Separate processes, resources and connection budgets |
| Database | Shared PostgreSQL |
| Accepted tradeoff | Coordinated releases and rollbacks |
| Future improvement | Database sharding if justified by measurements |

Updated [ADR 01](./docs/decisions/01-transaction-boundary.md), [architecture](./docs/architecture.md), [operations](./docs/operations.md) and [specs](./specs/implementation.md).

---

# Round 1 — Decision 02: Financial concurrency

## The problem

Imagine a user has **$100 MXN** and submits two bets of **$80 MXN** simultaneously.

Both requests reach different API replicas.

```mermaid
sequenceDiagram
    participant A as API Replica 1
    participant DB as PostgreSQL
    participant B as API Replica 2

    A->>DB: Read balance
    B->>DB: Read balance
    DB-->>A: $100
    DB-->>B: $100
    A->>A: Sufficient funds
    B->>B: Sufficient funds
    A->>DB: Accept $80 bet
    B->>DB: Accept $80 bet
```

Both validated against the same original balance. We potentially accepted $160 in bets with only $100 available.

**Wrapping these operations in a transaction is not sufficient by itself.** We must decide how concurrent transactions interact.

## Option A — Atomic conditional update

Instead of reading the balance, validating it in Go and updating it afterward, we delegate the validation and deduction to a single SQL statement.

```sql
UPDATE wallets
SET available_balance = available_balance - 8000,
    version = version + 1
WHERE wallet_id = $1
  AND available_balance >= 8000
  AND status = 'ACTIVE'
RETURNING available_balance;
```

Amounts are represented in centavos.

```mermaid
sequenceDiagram
    participant A as API Replica 1
    participant DB as PostgreSQL
    participant B as API Replica 2

    A->>DB: Deduct $80 if sufficient
    DB->>DB: Lock wallet row
    B->>DB: Deduct $80 if sufficient
    Note over B,DB: Waits for first transaction
    DB-->>A: Remaining $20
    A->>DB: COMMIT
    DB->>DB: Reevaluate condition
    DB-->>B: Zero rows updated
```

PostgreSQL's Read Committed isolation re-evaluates the update condition after a competing transaction commits. [PostgreSQL documentation](https://www.postgresql.org/docs/current/transaction-iso.html#XACT-READ-COMMITTED)

**Advantages**
- Single database statement for validation and deduction.
- Minimal application logic.
- No application-level distributed locking.
- Different wallets can be processed concurrently.

**Disadvantages**
- Best suited to conditions contained in a single row.
- Complex business rules become harder to express.
- Zero updated rows could mean insufficient funds, a frozen account or a nonexistent wallet.

## Option B — Pessimistic locking

We explicitly lock the wallet before performing business validations.

```sql
BEGIN;

SELECT available_balance, status
FROM wallets
WHERE wallet_id = $1
FOR UPDATE;

-- Validate business rules in Go.

UPDATE wallets
SET available_balance = available_balance - 8000
WHERE wallet_id = $1;

COMMIT;
```

While the first transaction owns the lock, competing updates must wait.

**Advantages**
- More flexibility to implement complex business rules in Go.
- Easier to provide precise rejection reasons.
- Straightforward mental model.

**Disadvantages**
- Additional database round trips.
- Locks remain held during application validation.
- Greater contention if transactions become long.
- Potential deadlocks when multiple resources are locked inconsistently.

## Option C — Optimistic concurrency control

Each wallet maintains a version number.

```sql
UPDATE wallets
SET available_balance = 2000,
    version = version + 1
WHERE wallet_id = $1
  AND version = 15;
```

Both requests initially read version 15 and validate the balance. The first succeeds and changes it to 16. The second fails because version 15 no longer exists.

The application reloads the wallet and evaluates the operation again.

**Advantages**
- Useful when conflicts are uncommon.
- Business rules remain in Go.
- No explicit lock held between reading and updating.

**Disadvantages**
- Requires retry and conflict-handling logic.
- Unrelated wallet changes can invalidate an operation.
- Increased latency under contention.

## Option D — Serializable isolation

We delegate broader concurrency conflict detection to PostgreSQL.

```sql
BEGIN TRANSACTION ISOLATION LEVEL SERIALIZABLE;

-- Read wallet
-- Validate business rules
-- Deduct funds
-- Register bet

COMMIT;
```

PostgreSQL rejects transactions when necessary to preserve an outcome equivalent to serial execution. The application must handle serialization failures by retrying the entire transaction.

**Advantages**
- Strong consistency guarantees.
- Useful for invariants spanning multiple records.
- Supports more complex financial rules.

**Disadvantages**
- Additional database overhead.
- Transaction retries.
- Less predictable latency under contention.
- Requires consistent participation by relevant writers.

## Comparison

| Criteria | A. Atomic update | B. Pessimistic | C. Optimistic | D. Serializable |
|---|---|---|---|---|
| Prevents overspending when implemented correctly | Yes | Yes | Yes | Yes |
| Implementation complexity | Low | Low–medium | Medium | Medium |
| Database round trips | Low | Higher | Higher | Higher |
| Complex business rules | Limited | Good | Good | Excellent |
| Conflict handling | Wait and recheck | Wait | Retry | Retry |
| Single-wallet debit suitability | Excellent | Excellent | Good | Good |
| Multi-row invariants | Limited | Explicit locks | More complex | Strong |

## My recommendation — Option A

I would start with atomic conditional updates using PostgreSQL Read Committed isolation.

Our fundamental spending invariant is simple:

```text
Available balance >= requested amount
AND wallet status = ACTIVE
```

We should apply the same mechanism to both:

- Bet placement.
- Withdrawal reservations.

Otherwise, a withdrawal and a bet could compete for the same money.

Additionally, I would introduce a database constraint as a second line of defense:

```sql
CHECK (available_balance >= 0)
```

This is not a replacement for concurrency control.

## How we will validate this decision

These become acceptance criteria for our Go proof.

| Test | Initial balance | Concurrent operations | Expected result |
|---|---:|---|---|
| Overspending | $100 | 2 × $80 bets | 1 accepted, $20 remaining |
| Valid concurrent spending | $100 | 2 × $40 bets | 2 accepted, $20 remaining |
| High contention | $100 | 100 × $10 bets | 10 accepted, $0 remaining |
| Cross-operation race | $100 | $80 bet + $50 withdrawal | Only one succeeds |
| Transaction rollback | $100 | Failure after deduction | $100 remaining |
| Frozen wallet | $100 | $20 bet | Rejected |

We'll run these against real PostgreSQL with independent connections, not mocks.

The [proposed ADR 02](./docs/decisions/02-money-integrity.md) remains open.

## Key Learnings:

1. ACID does not automatically protect every business invariant.
2. Atomic conditional updates and pessimistic locking both use database locks; the difference is when and how we acquire them.
3. We should serialize competing operations on the same wallet, not operations across the entire platform.

---

**My question for this gate:** Would you prefer Option A's simplicity and shorter database interaction, or Option B's flexibility to implement more sophisticated financial validations in Go?

I'm particularly interested in whether you foresee our wallet requiring more complex validations that would justify explicit pessimistic locking from day one.

> before proceding what do you mean with this :&#x20;
>
> | Accepted tradeoff | Coordinated releases and rollbacks |
> | ----------------- | ---------------------------------- |

It means that although our workloads **scale independently, they share the same application version and release lifecycle.**

Let me illustrate.

## Scenario 1 — Deploying a new feature

Imagine we are currently running:

| Workload | Version | Replicas |
|---|---|---:|
| API | v1.0 | 10 |
| Settlement | v1.0 | 5 |
| Event Publisher | v1.0 | 2 |

We implement a new withdrawal validation rule inside the Wallet module.

Because we build a single Docker image, we produce `v1.1` containing the entire application.

Our intended deployment state becomes:

| Workload | Version | Replicas |
|---|---|---:|
| API | v1.1 | 10 |
| Settlement | v1.1 | 5 |
| Event Publisher | v1.1 | 2 |

Even though we only modified Wallet, we release a new version of the entire application.

**This does not mean we must restart everything simultaneously.** We can use rolling deployments, canary releases and independent deployment stages.

## Scenario 2 — Rolling back a production issue

Imagine `v1.2` contains two changes:

- Wallet: improved fraud prevention.
- Settlement: improved settlement performance.

After deployment, we discover a critical bug in Settlement.

If we roll back the entire application to `v1.1`, we also lose the Wallet fraud prevention improvement, even though it works perfectly.

That's the tradeoff.

## Can we roll back only Settlement?

**Yes, technically we can.** Since we have independent runtime environments, we could temporarily run:

| Workload | Version | Status |
|---|---|---|
| API | v1.2 | Healthy |
| Settlement | v1.1 | Rolled back |
| Event Publisher | v1.2 | Healthy |

However, we must guarantee compatibility between versions, especially regarding:

- Database schemas.
- Event contracts.
- Financial business rules.
- Data written by newer versions.

Otherwise, we reintroduce the version inconsistency problem you identified earlier.

Also, rolling back application code does not reverse financial transactions that have already committed.

## My recommendation

I would refine our deployment strategy to support:

- **One codebase.**
- **One versioned Docker image.**
- **Independent deployment stages per workload.**
- **Independent scaling policies.**
- **Independent emergency rollbacks, subject to compatibility.**
- **Coordinated target versions**, avoiding permanent version divergence.

```mermaid
flowchart TD
    A[Git Repository] --> B[Build and Test]
    B --> C[Docker Image v1.2]

    C --> D[Deploy API]
    C --> E[Deploy Settlement]
    C --> F[Deploy Publisher]

    D --> G[Independent rollback]
    E --> H[Independent rollback]
    F --> I[Independent rollback]
```

This gives us a middle ground without introducing microservices.

## Key Learnings:

1. A single Docker image does not require simultaneous deployments.
2. Independent rollbacks are possible if we maintain backward compatibility.
3. Coordinated releases mean targeting consistent application versions, not necessarily deploying everything at the same time.

**Would you like us to adopt this refined deployment strategy as part of ADR 01?** I think it better reflects your priorities around scaling and failure isolation.

> Please add also as future implementation the cover of this tradeoff. I am good with option B, looking the wallet row is ok, is not 2 users requesting the same target.

<details><summary>1 previous message</summary>

> <details><summary>Ran a command, called a tool</summary>
>
> MCP tool call
>
> engram.mem_save
>
> ```json
> {
>   "title": "Choose wallet row locking for spend authorization",
>   "type": "decision",
>   "topic_key": "architecture/wallet-spend-guard",
>   "content": "**What**: User chose Option B, SELECT … FOR UPDATE on the wallet row, for the spend concurrency decision. Defer deployment rollback mitigation to future work.\n**Why**: Independent users normally have different wallet rows. Contention for the same wallet is acceptable.\n**Where**: docs/decisions/02-money-integrity.md, specs/implementation.md, docs/decisions/01-transaction-boundary.md\n**Learned**: Apply locking consistently to stakes and withdrawal holds; pause after Round 1."
> }
> ```
>
> ```text
> {"id":1962,"judgment_required":false,"project":"draftea_challenge","project_path":"/Users/eduzuniga/Development/draftea_challenge","project_source":"git_root","result":"Memory saved: \"Choose wallet row locking for spend authorization\" (decision)","sync_id":"obs-07bd9d036dfd5ca3"}
> ```
>
> - Ran `git status -sb; cat docs/decisions/*.md docs/architecture.md docs/operations.md docs/data-and-events.md specs/implementation.md; wc -c ai/notes.md; rg -n -i 'conditional|guarded|optimistic|re-?check|spend|lock|release|rollback' -g '*.md'`
>
> </details>
</details>

> Please add also as future implementation the cover of this tradeoff. I am good with option A, looking the wallet row is ok, is not 2 users requesting the same target.

<details><summary>1 previous message</summary>

> I’ll record Option A: PostgreSQL locks the wallet row as part of the conditional update, without a separate `SELECT FOR UPDATE`. I’ll also add workload-specific rollback as future work, with a compatibility test before we allow mixed versions.
</details>

## ✅ Decision 02 — Accepted: Option A

**Atomic conditional updates with PostgreSQL Read Committed isolation.**

I agree with your reasoning. Different users normally operate on different wallet rows, so there is no reason to serialize their operations against each other.

PostgreSQL automatically locks the affected row during the `UPDATE`, without requiring a separate `SELECT FOR UPDATE`.

I've also added a test specification to demonstrate that a locked wallet A does not prevent wallet B from completing a transaction.

### Updated deliverables

- [ADR 01 — Deployment architecture](./docs/decisions/01-transaction-boundary.md)
- [ADR 02 — Financial concurrency](./docs/decisions/02-money-integrity.md)
- [Data and events — Wallet spend contract](./docs/data-and-events.md)
- [Operations](./docs/operations.md)
- [Implementation and testing specifications](./specs/implementation.md)

## Future implementation backlog

| Improvement | Purpose |
|---|---|
| Database sharding | Address shared writer saturation if measurements justify it. |
| Independent workload rollbacks | Recover individual workloads without reverting unrelated fixes. |
| Version compatibility gates | Validate database schemas, events and financial rules before allowing mixed versions. |

These are documented as future work, not implemented capabilities.

## Round 1 — Completed

| Decision | Selection | Status |
|---|---|---|
| 01 — Architecture | Modular monolith with independently scalable workloads | ✅ Accepted |
| 02 — Concurrency | Atomic conditional updates with row-level locking | ✅ Accepted |

## Round 2 — Betting lifecycle

Our next decision gates will be:

| Gate | Problem to solve |
|---|---|
| 03 — Odds and market closure | How do we guarantee that a bet is accepted at valid odds when prices change multiple times per second? |
| 04 — Settlement | How do we settle 500,000 bets within the required deadlines and recover from failures? |
| 05 — Corrections | What happens when a winner has already withdrawn money and the provider reverses the result? |

## Key Learnings:

1. Financial contention should be isolated at the wallet level.
2. Independent workload scaling does not require independent application releases.
3. Compatibility testing is necessary before introducing independent emergency rollbacks.

**Round 1 is closed. Let's pause here for your review before starting Round 2.**

> Let's move to round 2

<details><summary>1 previous message</summary>

> I’ll start Round 2 with the race between placing a bet and closing a market. The brief names the odds provider as the price authority, but it doesn’t say whether a displayed price is guaranteed or when betting must stop. I’ll keep both assumptions open for review.
</details>

# Round 2 — Betting lifecycle

This round covers three decisions that are closely related:

| Gate | Decision | Status |
|---|---|---|
| 03 | Odds consistency and market closure | 🟡 In discussion |
| 04 | Settlement architecture and recovery | Pending |
| 05 | Result corrections and financial compensation | Pending |

---

# Decision 03 — Odds consistency and market closure

## 1. Understanding the problem

The brief establishes that:

- An external odds service is the source of truth.
- Prices change many times per second.
- Users place bets at specific odds.
- Placement latency must remain below 400 ms at p99.
- Placement availability must reach 99.95% during live events.

These requirements create a conflict between **consistency, latency and availability**.

Imagine the following scenario:

| Time | Event |
|---|---|
| 00 ms | User sees odds of 2.10 |
| 50 ms | User submits a $100 bet |
| 80 ms | Odds provider changes the price to 1.85 |
| 120 ms | Our API processes the request |
| 150 ms | Bet is ready to be accepted |

Which odds should we accept?

The difference is significant:

- At **2.10**, the potential gross payout is $210.
- At **1.85**, the potential gross payout is $185.

We cannot silently change the financial agreement.

## 2. Option A — Guaranteed price quotes

The external provider issues a time-limited, binding quote before the user submits the bet.

An illustrative quote could look like:

```json
{
  "quote_id": "qt_12345",
  "market_id": "market_100",
  "selection_id": "team_a",
  "odds": "2.10",
  "stake_minor": 10000,
  "currency": "MXN",
  "expires_at": "2026-12-14T20:00:02Z",
  "market_version": 42
}
```

The quote would be authenticated and bound to the intended customer and betting terms.

```mermaid
sequenceDiagram
    participant U as User
    participant O as Odds Provider
    participant B as Betting Module
    participant DB as PostgreSQL

    U->>O: Request quote
    O-->>U: Guaranteed quote at 2.10
    U->>B: Place bet with quote
    B->>B: Verify authenticity and terms
    B->>DB: Begin transaction
    B->>DB: Conditional wallet debit
    B->>DB: Validate market and quote expiry
    B->>DB: Register bet at 2.10
    B->>DB: Commit
    B-->>U: Bet accepted
```

If the provider guarantees the quote despite subsequent price movements, we can honor it while it remains valid and the market is open.

**Advantages**

- No synchronous provider call during placement.
- Better latency predictability.
- Explicit agreement between user and platform.
- Auditable evidence of the accepted price.

**Disadvantages**

- Requires the provider to support guaranteed quotes.
- Introduces financial exposure during the validity window.
- Requires expiration, authentication and replay protection.
- Provider outages still affect the issuance of new quotes.

**Important:** A signed quote proves authenticity, but it does not automatically guarantee that the provider will honor an outdated price. That requires an explicit business contract.

## 3. Option B — Synchronous price reservation

Every placement requests confirmation and reservation from the odds provider.

```mermaid
sequenceDiagram
    participant U as User
    participant B as Betting Module
    participant O as Odds Provider
    participant DB as PostgreSQL

    U->>B: Place bet at 2.10
    B->>O: Reserve price 2.10

    alt Price available
        O-->>B: Reservation confirmed
        B->>DB: Execute placement transaction
        B-->>U: Bet accepted
    else Price changed
        O-->>B: Current price 1.85
        B-->>U: Price changed, confirmation required
    end
```

**Advantages**

- The external provider controls price acceptance directly.
- Reduced exposure to stale prices.
- Clear rejection when the requested price is no longer available.

**Disadvantages**

- Additional network latency on every placement.
- Direct dependency on external availability.
- Reservation expiry and recovery requirements.
- Provider must support our peak throughput.

### Impact on our latency budget

Illustrative estimates, not benchmarks:

| Operation | Budget |
|---|---:|
| Gateway and authentication | 30 ms |
| Application validation | 20 ms |
| External odds reservation | 150 ms |
| Database transaction | 80 ms |
| Response processing | 20 ms |
| Remaining headroom | 100 ms |
| **Total** | **400 ms** |

At peak burst, the provider would need to handle up to **12,000 reservation requests per second**.

Also, simply requesting the latest price instead of reserving it would not solve the original problem. The price could change again before our transaction completes.

## 4. Option C — Real-time odds stream with local validation

The external provider continuously publishes price updates.

We maintain a local representation of the latest known odds.

```mermaid
flowchart LR
    O[Odds Provider] --> S[Odds Stream]
    S --> C[(Local Odds Cache)]
    U[User] --> B[Betting Module]
    B --> C
    B --> DB[(PostgreSQL)]
```

When the user submits a bet, we compare their requested price and version against our local copy.

```text
Requested odds: 2.10
Requested version: 42

Current odds: 1.85
Current version: 43

Result: PRICE_CHANGED
```

**Advantages**

- Very low validation latency.
- No synchronous provider dependency.
- Scales efficiently for frequent price lookups.
- Can reuse the stream for market suspension signals.

**Disadvantages**

- Network delays introduce stale prices.
- Out-of-order updates require version handling.
- Stream interruptions require freshness monitoring.
- Cannot guarantee that the local price is the provider's latest price.

We would need to suspend affected markets when the feed becomes unreliable. Even then, there is a window of exposure.

## 5. Comparison

| Criteria | A. Guaranteed quotes | B. Synchronous reservation | C. Local odds stream |
|---|---|---|---|
| Placement latency | Low | Higher | Low |
| External call during placement | No | Yes | No |
| Price guarantee | Contractual | Contractual | No |
| Exposure to feed lag | Lower | Lower | Higher |
| Placement availability | Better with valid quotes | Provider-dependent | Better while feed is healthy |
| Operational complexity | Medium | Medium | Medium–high |
| Main dependency | Quote guarantees | Provider latency and capacity | Stream freshness |

## 6. A second problem — Market closure

Regardless of the pricing option, we have another race condition.

Imagine a goal occurs while a user is placing a bet. The market closes, and settlement begins.

```mermaid
sequenceDiagram
    participant B as Betting
    participant DB as PostgreSQL
    participant S as Settlement

    B->>DB: Market is OPEN?
    DB-->>B: Yes
    S->>DB: Close market
    S->>DB: Retrieve open bets
    B->>DB: Insert new bet
    Note over B,S: Bet potentially missed by settlement
```

We could end up accepting a bet that settlement never processes.

### Proposed solution — Shared market lock

PostgreSQL provides a different type of lock for this scenario:

```sql
SELECT status, version
FROM markets
WHERE market_id = $1
FOR SHARE;
```

Unlike an exclusive row lock, multiple placement transactions can acquire shared locks on the same market concurrently. An update that closes the market must wait for those locks to be released. [PostgreSQL locking documentation](https://www.postgresql.org/docs/current/explicit-locking.html#LOCKING-ROWS)

| Operation | Concurrent behavior |
|---|---|
| User A places a bet | Allowed |
| User B places a bet | Allowed |
| User C places a bet | Allowed |
| Settlement closes the market | Waits for admitted placements |
| New placement after closure | Rejected |

We would perform this final check after the uncommitted wallet deduction, so waiting for a busy wallet does not unnecessarily hold the market open.

If the market has already closed, we roll back the entire placement transaction.

### Limitation

This protects us against **local concurrency**, not delayed external notifications.

If the provider suspended a market two seconds ago but we haven't received the notification yet, our database cannot know that. We need an explicit agreement about which cutoff is authoritative.

There is also a new performance consideration: unlike wallets, thousands of users may target the same market. We must benchmark shared-lock contention.

## 7. My recommendation

I would propose **Option A — Guaranteed quotes, combined with a transactional market closure check**, subject to provider capabilities.

For security and correctness:

- Authenticated quotes with immutable financial terms.
- Customer and selection binding.
- Single-use quote identifiers.
- Expiration validated against server-controlled time.
- Market suspension and reopening version checks.
- No automatic price changes without user consent.
- Previously accepted requests remain replayable through idempotency, even after quote expiration.

I've recorded this as a proposal, not an accepted decision:

- [ADR 03 — Odds and market closure](./docs/decisions/03-odds-and-closure.md)
- [Updated assumptions](./docs/assumptions.md)
- [Validation scenarios](./specs/implementation.md)

## Key Learnings:

1. Price freshness and price guarantees are different requirements.
2. A synchronous price lookup alone does not eliminate the race condition.
3. Protecting market closure requires coordination between placement and settlement, even with guaranteed quotes.

---

**Before choosing an implementation, I would like to discuss the business rule with you.**

If a user requests odds of 2.10 and the price changes to 1.85 milliseconds later, which behavior do you prefer?

- **A.** Honor 2.10 within a short, provider-guaranteed validity window.
- **B.** Reject the bet and require explicit confirmation of the new price.
- **C.** Allow the user to configure whether they accept price changes, potentially accepting only improvements.

My preference is **A**, assuming the provider supports it, with **B** whenever the guarantee expires or is invalidated.

> Answering your question I am thinking in something like :
>
> User request bet with odds 2.0 -> while processing the bet the provider change the odds and now is 1.30 -> User must confirm he is ok, ui must explain why this change -> user confirms new odds update, provider keep the odds and bet is placed. Also would be interesting to have a disclaimer where users can "Always accept odds change" (this with respective terms and conditions). This must be logged in the assumptions

<details><summary>1 previous message</summary>

> I’ll record confirmation as the default and “Always accept odds changes” as an optional, revocable setting. I’ll also update the test cases so a price change can’t trigger a debit before the user agrees.
</details>

I like this approach. It prioritizes **explicit user consent, transparency and financial integrity**.

It also changes my original recommendation: rather than guaranteeing the initial displayed odds, we should reserve the odds the user ultimately authorizes.

## Proposed placement flow

```mermaid
sequenceDiagram
    participant U as User
    participant B as Betting
    participant O as Odds Provider
    participant DB as PostgreSQL

    U->>B: Place $100 bet at 2.00
    B->>O: Reserve odds 2.00
    O-->>B: Price changed to 1.30
    B-->>U: ODDS_CHANGED

    Note over U,DB: No money deducted

    U->>B: Confirm odds 1.30
    B->>O: Reserve odds 1.30
    O-->>B: Reservation confirmed
    B->>DB: Execute atomic placement
    DB-->>B: Committed
    B-->>U: Bet accepted at 1.30
```

If the price changes again before reservation, we repeat the confirmation process.

## Expected user experience

Although frontend implementation is out of scope, we need to define what information the backend provides.

> **The odds have changed**
>
> Live market conditions have changed since you submitted your bet.
>
> | | Previous | Updated |
> |---|---:|---:|
> | Odds | 2.00 | 1.30 |
> | Stake | $100 | $100 |
> | Potential return | $200 | $130 |
>
> ☐ Always accept odds changes  
> *Your potential return may increase or decrease. Terms and conditions apply.*
>
> **Cancel** · **Accept new odds**

## Standing consent

I would introduce three potential policies:

| Policy | Behavior |
|---|---|
| `REQUIRE_CONFIRMATION` | Always request confirmation. Default. |
| `ACCEPT_BETTER_ODDS` | Automatically accept improvements only. |
| `ACCEPT_ALL_CHANGES` | Automatically accept increases and decreases. |

For the third option, I recommend these safeguards:

- Disabled by default.
- Explicit, revocable consent.
- Versioned terms and conditions.
- Server-side validation of preferences.
- Audit records containing original odds, accepted odds and consent evidence.
- No automatic changes to stake, currency or selection.

Whether unrestricted automatic acceptance is permitted remains a question for Draftea's product and compliance teams.

## Documentation updated

- [Assumptions](./docs/assumptions.md) — Confirmation and standing consent.
- [ADR 03](./docs/decisions/03-odds-and-closure.md) — Revised pricing strategy.
- [Validation specifications](./specs/implementation.md) — Price changes, cancellation, duplicate confirmations and consent revocation.

Both the assumptions document and ADR 03 were verified to fit within one printed page on A4 and Letter.

## Key Learnings:

1. User confirmation is a new action within the same betting intent, not a duplicate placement.
2. We must never hold a database transaction open while waiting for user confirmation.
3. Price acceptance and provider price protection are separate responsibilities.

**One concern before closing this part of the decision:** If someone enables automatic acceptance and their odds drop from 5.00 to 1.10, should we still automatically accept?

I would recommend introducing an optional **maximum acceptable odds decrease**, beyond which explicit confirmation is always required. This would protect users from extreme price movements without removing the convenience of automatic acceptance.

> I agree good catch !

Recorded. ✅

Automatic acceptance will have a **maximum permitted odds decrease**, requiring explicit confirmation beyond that threshold.

For example, using a hypothetical 10% limit:

| Original odds | Updated odds | Behavior |
|---:|---:|---|
| 2.00 | 2.20 | Automatically accept |
| 2.00 | 1.90 | Automatically accept |
| 2.00 | 1.80 | Automatically accept |
| 2.00 | 1.79 | Require confirmation |
| 2.00 | 1.30 | Require confirmation |

The actual threshold remains a product and compliance decision.

Updated [assumptions](./docs/assumptions.md), [ADR 03](./docs/decisions/03-odds-and-closure.md) and [test specifications](./specs/implementation.md).

## Key Learnings:

1. The threshold must reference the **original requested odds**, preventing multiple small decreases from bypassing the limit.
2. Automatic acceptance must remain optional, revocable and auditable.

**Next:** We still need to finalize the technical mechanism for provider price reservation and market closure before moving to Decision 04 — Settlement.

> Let's move to the technical implementation of the odds reservation and market closure. What options do we have and what are the tradeoffs?

<details><summary>1 previous message</summary>

> I’ll separate the provider’s price guarantee from our database’s market-close rule. They solve different races, and the brief doesn’t say whether the provider can guarantee either one. I’ll document the options and keep the recommendation open for review.
</details>

# Decision 03 — Technical implementation

I would separate this decision into two independent technical problems:

- **03A — Odds reservation:** How do we guarantee the financial terms the user accepted?
- **03B — Market closure:** How do we prevent a bet from being accepted after a market closes or being missed during settlement?

They require different mechanisms.

# 03A — Odds reservation

## Option A — Pre-issued signed quotes

The odds provider generates a signed, short-lived quote that our backend can validate locally.

```mermaid
sequenceDiagram
    participant U as User
    participant P as Odds Provider
    participant B as Betting
    participant DB as PostgreSQL

    U->>P: Request odds
    P-->>U: Signed quote
    U->>B: Submit bet and quote
    B->>B: Validate signature and terms
    B->>DB: Execute placement transaction
    B-->>U: Bet accepted
```

**Advantages**
- No external network call during placement.
- Lower latency.
- Can process existing valid quotes during short provider outages.

**Disadvantages**
- Requires the provider to guarantee previously issued prices.
- Exposure to price movements during the validity window.
- Doesn't naturally match our decision to notify users when displayed odds change before submission.

---

## Option B — Synchronous compare-and-reserve

This is my preferred approach.

The provider exposes an operation that **atomically compares the requested price against the current price and reserves it if valid.**

An illustrative contract:

```http
POST /odds/reservations
Idempotency-Key: attempt-123
```

```json
{
  "market_id": "market-100",
  "selection_id": "team-a",
  "expected_odds": "2.00",
  "stake_minor": 10000,
  "currency": "MXN",
  "minimum_accepted_odds": "2.00"
}
```

The minimum accepted odds would be calculated by our backend according to the user's authorized preferences.

### Possible responses

| Response | Behavior |
|---|---|
| `RESERVED` | Continue with placement at the authorized price. |
| `PRICE_CHANGED` | Request user confirmation. |
| `MARKET_SUSPENDED` | Reject placement. |
| `MARKET_CLOSED` | Reject placement. |
| Timeout | Resolve the original request; do not assume success. |

A successful reservation might return:

```json
{
  "reservation_id": "res-789",
  "odds": "2.00",
  "market_version": 42,
  "expires_at": "2026-12-14T20:00:02Z",
  "status": "RESERVED"
}
```

### Execution order

```mermaid
sequenceDiagram
    participant U as User
    participant B as Betting
    participant P as Odds Provider
    participant DB as PostgreSQL

    U->>B: Place bet
    B->>B: Validate request and consent
    B->>P: Compare and reserve odds

    alt Price changed outside authorized terms
        P-->>B: PRICE_CHANGED
        B-->>U: Request confirmation
    else Price reserved
        P-->>B: Reservation and expiration
        B->>DB: BEGIN
        B->>DB: Conditional wallet debit
        B->>DB: Validate market and reservation
        B->>DB: Insert bet, ledger and outbox
        B->>DB: COMMIT
        B-->>U: Bet accepted
    end
```

Notice that **the provider call happens before opening the database transaction**.

We don't want to hold wallet locks while waiting for an external service.

### What happens if something fails?

| Failure | Recovery |
|---|---|
| Provider reserves odds but application crashes | Unused reservation expires automatically. |
| Provider response is lost | Retry or query using the same attempt identifier. |
| Insufficient wallet balance | Reject placement and allow reservation to expire. |
| Reservation expires during processing | Roll back transaction and request fresh terms. |
| Market closes during processing | Roll back transaction. |
| Commit succeeds but client times out | Replay the original acceptance response. |

**Important assumption:** The reservation guarantees a price without requiring an additional external confirmation to finalize it. The brief does not establish that the provider supports this capability.

### Advantages

- Matches our user confirmation requirements.
- Provider remains the authority for prices.
- No distributed financial transaction if the reservation is only a temporary price guarantee.
- Straightforward recovery through expiration and idempotency.

### Disadvantages

- External dependency on every placement.
- Additional network latency.
- Provider must support high throughput and idempotent requests.
- Provider outages directly affect placement availability.

---

## Option C — Streaming odds with a local cache

```mermaid
flowchart LR
    P[Odds Provider] --> S[Event Stream]
    S --> R[(Redis)]
    U[User] --> B[Betting]
    B --> R
    B --> DB[(PostgreSQL)]
```

We maintain the latest known odds locally, using versioned updates from the provider.

**Advantages**
- Very low validation latency.
- Less synchronous dependency on the provider.
- Efficient for serving large volumes of odds reads.

**Disadvantages**
- Network delays can produce stale prices.
- Requires handling missing and out-of-order updates.
- Cannot provide an authoritative price guarantee by itself.

I would consider this as a **complementary optimization**, not the final authority for accepting a bet.

---

## Option D — Reservation and external confirmation

This is necessary if the provider requires explicit confirmation that a reserved price was consumed.

```mermaid
flowchart LR
    A[Reserve odds] --> B[Hold funds]
    B --> C[Create pending bet]
    C --> D[Confirm with provider]
    D --> E[Finalize bet]
```

This introduces a distributed workflow, typically implemented using a Saga.

**Advantages**
- Explicit coordination with the provider.
- Supports providers that need to manage financial exposure themselves.

**Disadvantages**
- Pending bets and reserved funds.
- Compensation and reconciliation mechanisms.
- Ambiguous external outcomes.
- More infrastructure and operational complexity.

I would avoid this unless the provider contract requires it.

## Reservation comparison

| Criteria | A. Signed quotes | B. Compare-and-reserve | C. Local cache | D. Reserve and confirm |
|---|---|---|---|---|
| Placement network calls to provider | 0 | 1 | 0 | 2+ |
| Price guarantee | Yes* | Yes* | No | Yes* |
| Matches our confirmation policy | Partially | Yes | Partially | Yes |
| Latency | Low | Medium | Low | Higher |
| Recovery complexity | Low | Low–medium | Medium | High |
| Operational complexity | Low | Medium | Medium | High |

\* Subject to provider guarantees.

### An important availability consideration

Suppose our application achieves 99.99% availability, but the odds provider achieves only 99.90%.

Under a simplified independent-failure model:

```text
0.9999 × 0.9990 = 99.89001%
```

We would miss the challenge's **99.95% placement availability target**.

We need to validate the provider's availability, latency and capacity before accepting Option B as a production decision. A circuit breaker can protect our infrastructure, but it cannot manufacture authoritative odds during an outage.

---

# 03B — Market closure

This is an interesting concurrency problem because, unlike wallets, **thousands of users can simultaneously target the same market**.

We cannot simply apply an exclusive lock to the market for every placement without introducing a potential serialization bottleneck.

## Option 1 — PostgreSQL shared row locks

Create a dedicated market admission table.

```sql
CREATE TABLE market_gate (
    market_id BIGINT PRIMARY KEY,
    state VARCHAR(20) NOT NULL,
    opening_version BIGINT NOT NULL
);
```

Possible market states:

```mermaid
stateDiagram-v2
    [*] --> OPEN
    OPEN --> SUSPENDED
    SUSPENDED --> OPEN
    OPEN --> CLOSED
    SUSPENDED --> CLOSED
    CLOSED --> [*]
```

- `OPEN`: Accepting bets.
- `SUSPENDED`: Temporarily unavailable.
- `CLOSED`: Permanently closed to new bets.

Result corrections do not reopen markets.

### During placement

```sql
SELECT state, opening_version
FROM market_gate
WHERE market_id = $1
FOR SHARE;
```

### During closure

```sql
UPDATE market_gate
SET state = 'CLOSED'
WHERE market_id = $1;
```

A shared lock allows concurrent placements while preventing a conflicting update from completing until admitted transactions finish. [PostgreSQL locking documentation](https://www.postgresql.org/docs/current/explicit-locking.html#LOCKING-ROWS)

```mermaid
sequenceDiagram
    participant A as Placement A
    participant B as Placement B
    participant DB as Market Gate
    participant S as Settlement

    A->>DB: FOR SHARE
    B->>DB: FOR SHARE
    DB-->>A: OPEN
    DB-->>B: OPEN

    S->>DB: UPDATE CLOSED
    Note over S,DB: Wait for active placements

    A->>DB: Commit
    B->>DB: Commit

    DB-->>S: Closure committed
    S->>DB: Retrieve all accepted bets
```

### Why a dedicated table?

We should **not store frequently changing odds on the row we're locking**.

Otherwise, every price update would compete with placement transactions.

The market gate should change only for admission-related events:

- Suspension.
- Reopening.
- Closure.

**Advantages**
- Fits our existing PostgreSQL architecture.
- No new infrastructure.
- Allows concurrent placements.
- Clear transactional ordering between placement and closure.

**Disadvantages**
- Popular markets become lock hotspots.
- Shared row locks have database bookkeeping overhead.
- Long-running placement transactions can delay market closure.

PostgreSQL uses MultiXact IDs to manage concurrent row locks, which introduces additional storage and maintenance considerations. [PostgreSQL MultiXact documentation](https://www.postgresql.org/docs/current/routine-vacuuming.html)

---

## Option 2 — PostgreSQL advisory locks

Instead of locking a physical database row, we acquire a logical lock identified by the market ID.

### Placement

```sql
SELECT pg_advisory_xact_lock_shared(100);
```

### Market closure

```sql
SELECT pg_advisory_xact_lock(100);
```

The locks are automatically released when the transaction terminates. After acquiring the lock, the application must read and validate the market state.

**Advantages**
- Avoids shared row-lock bookkeeping on the market record.
- No additional infrastructure.
- Flexible application-defined locking.

**Disadvantages**
- Every participating code path must explicitly follow the locking protocol.
- An accidental direct update can bypass the protection.
- More application discipline and lock-key management.
- Still consumes database lock resources.

[PostgreSQL advisory lock documentation](https://www.postgresql.org/docs/current/functions-admin.html#FUNCTIONS-ADVISORY-LOCKS)

---

## Option 3 — Ordered event processing by market

We route placement and closure commands through a partitioned message broker.

```mermaid
flowchart LR
    A[Placement A] --> Q
    B[Placement B] --> Q
    C[Close market] --> Q
    D[Placement C] --> Q

    subgraph Q[Market 100 partition]
        E[Bet A] --> F[Bet B]
        F --> G[Close]
        G --> H[Bet C]
    end

    Q --> W[Market Processor]
    W --> DB[(PostgreSQL)]
```

A processor handles commands in order:

```text
1. Bet A       → Accepted
2. Bet B       → Accepted
3. Close       → Market closed
4. Bet C       → Rejected
```

**Advantages**
- Explicit ordering.
- Replay and recovery capabilities.
- No need to coordinate competing market commands through row locks if the processor is the exclusive admission authority.

**Disadvantages**
- Popular markets create hot partitions.
- Additional infrastructure.
- Queue latency becomes part of placement latency.
- Maintaining synchronous responses becomes more complicated.
- Wallet concurrency still requires separate protection.

This is potentially useful at a different scale, but I wouldn't introduce it as our initial architecture.

## Market closure comparison

| Criteria | 1. Shared row locks | 2. Advisory locks | 3. Ordered processing |
|---|---|---|---|
| Additional infrastructure | None | None | Broker |
| Concurrent placements | Yes | Yes | Limited per partition |
| Implementation complexity | Low | Medium | High |
| Enforcement | Database row conflicts | Application protocol | Command routing |
| Main bottleneck | Hot market row | Lock manager | Hot partition |
| Fit for six engineers | Excellent | Good | Moderate |

---

# My recommendation

**Option B + Option 1: synchronous compare-and-reserve with PostgreSQL shared market locks.**

```mermaid
flowchart TD
    A[Placement request] --> B{Previously processed?}

    B -->|Yes| C[Return stored response]
    B -->|No| D[Reserve authorized odds]

    D -->|Changed| E[Request confirmation]
    D -->|Unavailable| F[Reject or retry safely]
    D -->|Reserved| G[Begin PostgreSQL transaction]

    G --> H[Claim idempotency key]
    H --> I[Conditional wallet debit]
    I -->|Insufficient| J[Decline]
    I -->|Successful| K[Shared market lock]

    K --> L{Open market and valid reservation?}
    L -->|No| M[Rollback]
    L -->|Yes| N[Bet + Ledger + Outbox]
    N --> O[Commit]
    O --> P[Accepted]
```

There is one important limitation that none of our local locking strategies solves.

## Who owns the authoritative market cutoff?

Consider:

| Time | Event |
|---|---|
| 10:00:00.000 | Provider suspends market |
| 10:00:00.050 | Our application receives a placement |
| 10:00:00.100 | Our application accepts the bet |
| 10:00:00.200 | Suspension notification arrives |

Our database behaved correctly according to its local state, but the provider had already suspended the market.

We need to explicitly choose between two contracts:

- **Local cutoff:** Placements are valid until our system processes the closure.
- **Provider-authorized cutoff:** The provider must authorize admission as part of the reservation, including the applicable suspension rules. A price guarantee alone is insufficient.

I favor **provider-authorized admission combined with local transactional closure**, assuming the provider supports it.

---

## Validation plan

| Test | Expected result |
|---|---|
| Odds change before reservation | Request confirmation unless authorized by standing consent |
| Reservation expires while waiting for wallet | Roll back |
| Provider timeout | No unauthorized placement |
| Two users place bets on the same market | Both can hold shared locks concurrently |
| Closure during placement | Deterministic acceptance or rejection |
| Suspension followed by reopening | Old reservation rejected |
| Worker crashes after closure | Settlement remains recoverable |
| Concentrated goal burst | Measure lock contention, closure delay and placement p99 |

I've updated the [proposed ADR 03](./docs/decisions/03-odds-and-closure.md), [technical data contracts](./docs/data-and-events.md) and [validation specifications](./specs/implementation.md). The ADR remains within its one-page limit.

## Key Learnings:

1. A price reservation should not require a distributed financial transaction unless the provider contract demands one.
2. Wallet contention and market contention require different locking strategies.
3. External price authority and external market admission authority are separate guarantees.

**I'd like your opinion on three choices before closing this gate:**

| Decision | My recommendation |
|---|---|
| Odds reservation | B — Synchronous compare-and-reserve |
| Market concurrency | 1 — PostgreSQL shared row locks |
| Authoritative cutoff | Provider-authorized admission with local transactional enforcement |

The one I would challenge most carefully is the market locking strategy, given our burst of 12,000 placements per second.

> Please explain me more about this ->
>
> | Market concurrency   | 1 — PostgreSQL shared row locks                                    |
> | -------------------- | ------------------------------------------------------------------ |
> | Authoritative cutoff | Provider-authorized admission with local transactional enforcement |
>
> Regarding the odds reservertion, all clear and agree with option B

## ✅ Decision 03A — Odds reservation accepted

We will use **Option B — Synchronous compare-and-reserve**, with explicit user confirmation and bounded automatic acceptance.

I've updated [ADR 03](./docs/decisions/03-odds-and-closure.md).

Now, let's understand the other two decisions separately because they solve different problems.

# 1. Market concurrency — PostgreSQL shared row locks

Let's imagine a football match between Mexico and Argentina.

We have three markets:

| Market ID | Market | Status |
|---|---|---|
| 100 | Mexico wins | OPEN |
| 101 | More than 2.5 goals | OPEN |
| 102 | Argentina scores next | OPEN |

Thousands of users are placing bets on market `100`.

Suddenly, the match ends, and we need to close the market and settle all its bets.

## What happens without locking?

```mermaid
sequenceDiagram
    participant A as User A
    participant DB as Database
    participant S as Settlement

    A->>DB: Is market 100 open?
    DB-->>A: Yes

    S->>DB: Close market 100
    S->>DB: Retrieve all open bets
    DB-->>S: 500,000 bets

    A->>DB: Insert accepted bet
    DB-->>A: Success

    Note over A,S: 500,001 bets exist but only 500,000 will be settled
```

We have a financial inconsistency.

User A has been charged, but their bet was not included in settlement.

We need to guarantee that placement and closure happen in a deterministic order.

## Why not use the same locking mechanism as wallets?

Remember our previous decision.

When updating a wallet, PostgreSQL locks the corresponding row so competing updates cannot modify it simultaneously.

That works well because different users generally have different wallets.

However, **thousands of users can target the same market.**

If we acquired an exclusive lock on the market for every placement, the result would look like this:

```mermaid
flowchart LR
    A[User A] --> Q
    B[User B] --> Q
    C[User C] --> Q
    D[User D] --> Q

    Q[Waiting queue] --> L[Exclusive lock]
    L --> M[Market 100]
```

Only one placement could hold that lock at a time.

For illustration, if each transaction held the exclusive market lock for 10 ms, we would have a theoretical maximum of approximately **100 placements per second on that market**.

That's a serious bottleneck.

## How shared locks solve this

PostgreSQL supports `FOR SHARE`.

Multiple transactions can acquire a shared lock on the same row simultaneously, but an operation attempting to update that row must wait.

```mermaid
flowchart TD
    A[User A] -->|Shared lock| M
    B[User B] -->|Shared lock| M
    C[User C] -->|Shared lock| M
    D[User D] -->|Shared lock| M

    M[(Market 100 OPEN)]

    S[Settlement] -->|Update waits for active locks| M
```

Think of it as a stadium entrance:

- Multiple people can enter simultaneously.
- When the gate closes, people already passing through must finish.
- Once closed, nobody else can enter.

### Technical implementation

Each placement transaction executes:

```sql
SELECT state, opening_version
FROM market_gate
WHERE market_id = 100
FOR SHARE;
```

The settlement process executes:

```sql
UPDATE market_gate
SET state = 'CLOSED'
WHERE market_id = 100;
```

The database coordinates the conflicting operations. We don't need Redis distributed locks or a custom synchronization service.

[PostgreSQL documentation — Row-level locks](https://www.postgresql.org/docs/current/explicit-locking.html#LOCKING-ROWS)

### Scenario A — Placement wins

```mermaid
sequenceDiagram
    participant A as Placement A
    participant B as Placement B
    participant DB as PostgreSQL
    participant S as Settlement

    A->>DB: Acquire shared lock
    B->>DB: Acquire shared lock
    DB-->>A: OPEN
    DB-->>B: OPEN

    S->>DB: Close market
    Note over S,DB: Waiting for placements

    A->>DB: Insert bet and commit
    B->>DB: Insert bet and commit

    DB-->>S: Market closed
    S->>DB: Retrieve all bets
    DB-->>S: Includes A and B
```

Both users are included in settlement.

### Scenario B — Closure wins

```mermaid
sequenceDiagram
    participant A as Placement
    participant DB as PostgreSQL
    participant S as Settlement

    S->>DB: Close market
    S->>DB: Commit

    A->>DB: Acquire shared lock
    DB-->>A: CLOSED
    A->>DB: Rollback transaction

    Note over A,DB: No money deducted
```

Both scenarios are financially consistent.

### What are the actual disadvantages?

Shared locks are not free.

- A popular market concentrates database locking activity.
- Slow placement transactions can delay closure.
- PostgreSQL needs to maintain information about concurrent locks.
- A connection failure or long-running transaction can introduce additional waiting.

That's why we should acquire the market lock **as late as possible** inside our transaction and release it quickly.

We should also keep frequently changing odds separate from the market admission row.

| Table | Responsibility |
|---|---|
| `wallets` | Available financial balance |
| `market_gate` | Whether a market accepts bets |
| `bets` | Accepted bets and their agreed odds |
| `ledger` | Financial movements |

Changes in odds should not compete with our market locks.

---

# 2. Authoritative cutoff — Who decides when betting stops?

This is a different problem.

Shared locks protect us from concurrency **inside our system**, but they cannot protect us from information we haven't received yet.

## Imagine this scenario

A user is watching a live football match. They see Mexico score a goal and immediately submit a bet before our platform receives the market suspension notification.

| Time | Event |
|---|---|
| 10:00:00.000 | Mexico scores |
| 10:00:00.050 | Provider suspends the market |
| 10:00:00.100 | User submits a bet |
| 10:00:00.150 | Our database still says `OPEN` |
| 10:00:00.200 | Our system accepts the bet |
| 10:00:00.350 | Suspension notification arrives |

Our database behaved perfectly according to its current information.

However, we accepted a potentially invalid bet.

There are two main approaches.

## Option A — Local authoritative cutoff

Our database determines when the market closes.

```mermaid
flowchart LR
    P[Provider] -->|Suspension event| B[Betting system]
    B --> M[(Market Gate)]
    U[User] --> B
```

If our database says the market is open, we can accept bets, subject to the pricing requirements.

**Advantages**

- Simple implementation.
- Fast local decision.
- Less dependency on the provider's admission capabilities.

**Disadvantages**

- Exposure to delayed notifications.
- Users may exploit information arriving faster than our market feed.
- We assume the financial consequences of accepting bets during that window unless otherwise agreed.

This approach is valid only if the business accepts that exposure.

## Option B — Provider-authorized cutoff with local enforcement

Since we've already agreed to call the external odds provider to reserve a price, we could require that operation to also authorize the placement.

The provider would answer two questions atomically:

1. Are these odds available?
2. Is this market currently accepting bets?

```mermaid
sequenceDiagram
    participant U as User
    participant B as Betting
    participant P as Odds Provider
    participant DB as PostgreSQL

    U->>B: Place bet
    B->>P: Reserve price and authorize admission

    alt Provider market suspended
        P-->>B: MARKET_SUSPENDED
        B-->>U: Bet rejected
    else Provider authorizes placement
        P-->>B: Authorized reservation
        B->>DB: Begin transaction
        B->>DB: Conditional wallet debit
        B->>DB: Check local market FOR SHARE

        alt Local market closed
            B->>DB: Rollback
        else Local market open
            B->>DB: Register bet and commit
        end
    end
```

An illustrative provider response could be:

```json
{
  "reservation_id": "res-789",
  "market_id": "100",
  "market_version": 42,
  "odds": "1.30",
  "admission_authorized": true,
  "authorized_at": "10:00:00.100",
  "expires_at": "10:00:00.600"
}
```

The advantage is that **we could obtain both guarantees in the same external request**.

### Why do we still need the local market lock?

Because the provider does not control our settlement process.

| Provider authorization | Local market | Result |
|---|---|---|
| Authorized | OPEN | Continue placement |
| Authorized | CLOSED | Reject |
| Rejected | OPEN | Reject |
| Rejected | CLOSED | Reject |
| Unknown | OPEN | Do not accept |

Both systems must agree.

The provider protects us against accepting unauthorized bets. PostgreSQL protects us against excluding accepted bets from settlement.

## 3. There is still one edge case

Imagine the provider authorizes a reservation, but the market is suspended milliseconds later, before our transaction completes.

| Time | Event |
|---|---|
| 100 ms | Provider authorizes reservation |
| 120 ms | Provider suspends market |
| 140 ms | Our system completes the placement |
| 160 ms | Our system receives suspension |

Is this bet valid?

That depends entirely on the provider contract.

### Contract A — Previously authorized reservations remain valid

The provider honors existing authorizations until their expiration, even if it stops issuing new ones.

This allows us to maintain our current local ACID transaction model, while still rejecting any placement that finds the local market closed.

### Contract B — Suspension immediately invalidates existing reservations

The provider revokes all outstanding reservations.

Our current implementation cannot guarantee compliance with this rule using delayed notifications alone. We would need a stronger provider-side final acceptance mechanism, potentially requiring pending bets and reconciliation.

This is an important ambiguity to document in the challenge.

---

# My recommendation

| Decision | Recommendation | Status |
|---|---|---|
| Odds reservation | Synchronous compare-and-reserve | ✅ Accepted |
| Market concurrency | PostgreSQL `FOR SHARE` | Proposed |
| Authoritative cutoff | Provider authorization + local market validation | Proposed |
| Reservation validity | Previously authorized reservations remain valid until expiry, subject to local closure | Proposed assumption |

We should explicitly acknowledge that the brief identifies the odds provider as the authority for **prices**, but does not establish that it is also the authority for **market admission**.

I've added that question to our [assumptions](./docs/assumptions.md).

## Key Learnings:

1. Wallet locks prevent double spending.
2. Market locks prevent settlement from missing accepted bets.
3. Provider authorization addresses exposure to delayed market information.
4. Reservation expiration and reservation revocation are different business rules.

**What do you think about adopting shared market locks and assuming that an authorized reservation remains valid until its expiration, provided our local market hasn't closed?** This would keep our architecture considerably simpler while making the external dependency explicit.

> Not fully understand for share strategy, the market concurrency is not clear for me, abiout the cutoff please let me know if I am wrong but I understood that when user places a bet it should ask if the market is closed just before commiting the bet.
>
> user bets -> system retrieves odds (if changes, notify to confirm or auto-accept according to what previously accepted)-> system check if market is still open with provider -> bets is commited.
>
> Now I understand that between the market availability request and the bet commitment migth be a window where just the market close, how we will handle that ?

You understood it correctly. In fact, you've identified the exact race condition we need to solve.

The confusing part is that we have **two different race conditions**, and `FOR SHARE` only solves one of them.

Let's separate them.

# 1. The race condition with the external provider

Your proposed flow is:

```mermaid
flowchart LR
    A[User places bet] --> B[Validate odds]
    B --> C[Check market availability]
    C --> D[Commit bet]
```

And your concern is what happens between C and D.

Imagine this timeline:

| Time | Event |
|---|---|
| 100 ms | User places bet |
| 150 ms | Provider confirms odds |
| 180 ms | Provider confirms market is open |
| 185 ms | ⚠️ Market closes |
| 190 ms | Our system commits the bet |

We have a 10 ms window where the information we received is no longer accurate.

Even if we check the market again, we cannot completely eliminate that window. We can only make it smaller.

This is known as a **Time-of-check to time-of-use (TOCTOU) race condition**.

## How do we solve it?

Instead of asking the provider **"Is the market open?"**, we should ask:

**"Can you authorize this specific bet at these odds right now?"**

There is a fundamental difference between those two operations.

| Market availability check | Market admission authorization |
|---|---|
| Returns current information | Grants permission for a specific operation |
| Information can immediately become outdated | Permission remains valid according to its contract |
| Does not reserve anything | Can protect the specific betting intent |

Think about purchasing a concert ticket.

- **Checking availability:** There are five tickets available. Someone else might buy them before you finish.
- **Reservation:** One ticket is reserved for you for a limited time, even if the remaining tickets sell out.

We want the second behavior.

### Proposed provider contract

Instead of making two separate requests to validate odds and market availability, we request both atomically.

```http
POST /bet-authorizations
```

```json
{
  "market_id": "100",
  "selection_id": "mexico_wins",
  "expected_odds": "2.00",
  "stake_minor": 10000,
  "currency": "MXN"
}
```

Response:

```json
{
  "authorization_id": "auth-123",
  "status": "AUTHORIZED",
  "odds": "2.00",
  "expires_at": "10:00:00.500"
}
```

Under our proposed assumption:

| Time | Event | Result |
|---|---|---|
| 100 ms | User places bet | |
| 150 ms | Provider authorizes this bet | Authorized |
| 180 ms | Provider closes market | No new authorizations |
| 190 ms | Our system completes placement | Valid if local checks pass |
| 200 ms | Another user attempts placement | Rejected |

The first authorization remains valid even though the market subsequently closes, provided the agreed validity conditions are satisfied.

**This must be explicitly supported by the provider.** We cannot implement that guarantee ourselves.

If the provider requires immediate revocation of all outstanding authorizations, we need a different architecture where the provider makes the final acceptance decision.

---

# 2. The market concurrency problem inside our system

Now forget about the external provider for a moment.

Imagine the provider has already authorized two different bets.

We have two API replicas working on those placements, and our settlement worker receives the market result.

```mermaid
flowchart TD
    A[API Replica 1<br/>Placing bet A] --> DB
    B[API Replica 2<br/>Placing bet B] --> DB
    C[Settlement Worker<br/>Closing market] --> DB

    DB[(PostgreSQL)]
```

Three independent processes are interacting with the same market.

The question is:

**How do we prevent settlement from starting before the bets currently being accepted finish their transactions?**

That's where `FOR SHARE` comes in.

## 3. Understanding `FOR SHARE`

Imagine we have this database table:

### `market_gate`

| market_id | status |
|---|---|
| 100 | OPEN |
| 101 | OPEN |
| 102 | CLOSED |

Every bet for market 100 executes the following query inside its transaction:

```sql
SELECT status
FROM market_gate
WHERE market_id = 100
FOR SHARE;
```

In simple terms, PostgreSQL interprets this as:

> I need to read this market's status. Other transactions can also read and share this lock, but nobody can modify this row until my transaction finishes.

That's it.

### Multiple users can place bets simultaneously

```mermaid
flowchart TD
    A[User A] -->|Shared lock| M
    B[User B] -->|Shared lock| M
    C[User C] -->|Shared lock| M

    M[(Market 100<br/>OPEN)]
```

None of these shared locks blocks the others.

Now settlement arrives and executes:

```sql
UPDATE market_gate
SET status = 'CLOSED'
WHERE market_id = 100;
```

PostgreSQL responds internally:

> I cannot modify this row yet. There are transactions holding shared locks. I must wait until they finish.

```mermaid
flowchart TD
    A[User A<br/>Processing] -->|Shared lock| M
    B[User B<br/>Processing] -->|Shared lock| M
    C[User C<br/>Processing] -->|Shared lock| M

    M[(Market 100<br/>OPEN)]

    S[Settlement Worker] -->|Waiting to update| M
```

When the three transactions commit or roll back, PostgreSQL releases their locks.

Settlement can now close the market.

This behavior is enforced by PostgreSQL itself. [PostgreSQL row-level locking documentation](https://www.postgresql.org/docs/current/explicit-locking.html#LOCKING-ROWS)

## 4. Let's simulate it with actual transactions

### Transaction A — User places bet

```sql
BEGIN;

-- Deduct funds conditionally
UPDATE wallets
SET available_balance = available_balance - 100
WHERE wallet_id = 1
  AND available_balance >= 100;

-- Acquire shared market lock
SELECT status
FROM market_gate
WHERE market_id = 100
FOR SHARE;

-- Validate OPEN status and authorization

-- Register bet and financial records
INSERT INTO bets (...);

COMMIT;
```

### Transaction B — Settlement closes market

```sql
BEGIN;

UPDATE market_gate
SET status = 'CLOSED'
WHERE market_id = 100;

-- Schedule settlement work

COMMIT;
```

There are only two valid outcomes, assuming both operations follow this protocol.

| Scenario | Result |
|---|---|
| Placement acquires its shared lock first | Settlement waits. The committed bet is included. |
| Closure updates and commits first | Placement observes `CLOSED` and rolls back, including the wallet deduction. |

We eliminate the scenario where a successful placement is missed by the settlement scan.

---

# 5. Putting both mechanisms together

Now let's combine the external provider authorization and our internal concurrency protection.

```mermaid
sequenceDiagram
    participant U as User
    participant API as Betting API
    participant P as Provider
    participant DB as PostgreSQL
    participant S as Settlement

    U->>API: Place bet
    API->>P: Authorize odds and admission
    P-->>API: Authorization valid for limited time

    API->>DB: BEGIN
    API->>DB: Conditional wallet debit
    API->>DB: SELECT market FOR SHARE
    DB-->>API: OPEN

    S->>DB: UPDATE market CLOSED
    Note over S,DB: Waiting for placement

    API->>DB: Validate authorization expiry
    API->>DB: Insert bet, ledger and outbox
    API->>DB: COMMIT

    DB-->>S: Market closure proceeds
    S->>DB: Commit closure
    S->>DB: Retrieve accepted bets

    API-->>U: Bet accepted
```

Each mechanism has a specific responsibility.

| Mechanism | Protects against |
|---|---|
| Provider odds reservation | Unexpected price changes |
| Provider admission authorization | Bets submitted after the provider's cutoff |
| Wallet conditional update | Overspending |
| Market `FOR SHARE` | Settlement missing concurrent placements |
| Database transaction | Partial financial operations |
| Idempotency | Duplicate placements |

# 6. Are there alternatives to shared locks?

Yes. One alternative is to have a separate processing queue for each market, where placement and closure commands are processed in order.

```text
Market 100

1. Place bet A
2. Place bet B
3. Place bet C
4. Close market
5. Place bet D → Rejected
```

Conceptually, this is attractive. However, it introduces additional infrastructure, ordering requirements and potential latency bottlenecks for popular markets.

Since we already selected PostgreSQL as our transactional store, I would first validate shared locks through concurrency and performance tests before introducing another architectural component.

## Key Learnings:

1. Checking market availability is not the same as obtaining authorization to place a bet.
2. `FOR SHARE` allows multiple placements simultaneously but prevents market closure from overtaking admitted transactions.
3. Database locking cannot solve external provider timing issues.
4. We cannot eliminate the network timing window merely by adding more availability checks.

---

**My proposed business assumption is that the provider authorization determines eligibility, not the timestamp of our database commit.** The authorization must still be valid at our final admission check, and our local market must remain open at that point.

If the provider cannot guarantee this behavior, we would need to reconsider synchronous authorization and introduce a pending-bet workflow.

Does that distinction between **checking availability** and **reserving permission** make sense to you?

> Now it's clear, I agree with FOR SHARE and the provider authorization strategy. Please log the assumption that existing authorizations remain valid until expiration and let's move to settlement.

<details><summary>1 previous message</summary>

> I’ll close Gate 03 and record the authorization rule as an assumption to confirm with the provider. For settlement, I’ll compare how each option handles 500,000 bets, a worker crash halfway through, and the risk of slowing down live placements.
</details>

## ✅ Decision 03 — Accepted

| Decision | Selection |
|---|---|
| Odds reservation | Synchronous compare-and-reserve |
| Price changes | Explicit confirmation or bounded automatic acceptance |
| Market concurrency | PostgreSQL `FOR SHARE` |
| Market cutoff | Provider authorization with local transactional enforcement |
| Authorization validity | Existing authorizations remain valid until expiration, subject to local admission checks |

The provider guarantee is explicitly documented as an **assumption requiring confirmation**, not an established capability.

Updated [ADR 03](./docs/decisions/03-odds-and-closure.md), [assumptions](./docs/assumptions.md), [architecture](./docs/architecture.md) and [data contracts](./docs/data-and-events.md).

---

# Decision 04 — Settlement architecture

This is arguably our most demanding scalability problem.

## 1. Understanding the requirements

The brief requires:

| Requirement | Target |
|---|---:|
| Open bets per popular market | 500,000 |
| Settled within 60 seconds | 95% |
| Settled within 5 minutes | 100% |
| Delivery guarantee from provider | At least once |
| Duplicate financial effects | Zero |
| Concurrent placement availability | 99.95% |

### Capacity calculation

```text
500,000 × 95% = 475,000 bets

475,000 / 60 seconds = 7,917 bets/second
```

However, we also need time to receive the result, validate it, close the market and distribute the work.

Assuming five seconds for those operations:

```text
475,000 / 55 seconds = 8,637 bets/second
```

I would establish an initial engineering target of **10,000 successful settlements per second**.

Importantly, we could be processing these workloads simultaneously:

| Workload | Operations per second |
|---|---:|
| Bet placement | 12,000 |
| Balance reads | 240,000 |
| Settlement | 10,000 |

This is where our shared database becomes a critical consideration.

## 2. What does settling a bet involve?

Let's assume three users placed bets on Mexico winning.

| User | Stake | Odds | Result | Financial operation |
|---|---:|---:|---|---:|
| A | $100 | 2.00 | Won | Credit $200 |
| B | $100 | 1.80 | Lost | No additional debit |
| C | $100 | 2.50 | Void | Refund $100 |

Remember that the stake was already deducted during placement.

Each settlement must:

1. Determine the outcome using the authoritative market result.
2. Calculate the payout using the accepted odds.
3. Register the settlement.
4. Record any financial movement.
5. Update the wallet when applicable.
6. Generate downstream events.
7. Prevent duplicate processing.

Now let's evaluate our architectural options.

# Option A — PostgreSQL-backed settlement jobs with batches

This would be my starting recommendation.

Instead of processing 500,000 bets individually or simultaneously, we divide the market into smaller, independently recoverable units of work.

```mermaid
flowchart TD
    RP[Results Provider] --> R[Result Handler]
    R --> M[Close market]
    M --> J[Create settlement run]

    J --> A[Bucket 1]
    J --> B[Bucket 2]
    J --> C[Bucket 3]
    J --> D[Bucket 256]

    A --> W1[Worker 1]
    B --> W2[Worker 2]
    C --> W3[Worker 3]
    D --> W4[Worker N]

    W1 --> DB[(PostgreSQL)]
    W2 --> DB
    W3 --> DB
    W4 --> DB
```

We already have independently scalable settlement workers from Decision 01.

### Step 1 — Receive the result

Imagine receiving:

```json
{
  "event_id": "result-789",
  "market_id": 100,
  "revision": 1,
  "winning_selection": "MEXICO",
  "status": "FINAL"
}
```

We authenticate the result and execute a transaction that:

- Persists the result.
- Closes the market.
- Creates a durable settlement run.
- Commits.

Only after committing do we acknowledge receipt.

### Step 2 — Divide the workload

We could initially divide the market into 256 logical buckets.

```text
500,000 bets / 256 buckets ≈ 1,953 bets per bucket
```

Assign each bet to a bucket based on its wallet ID:

```go
bucket := hash(walletID) % 256
```

Why wallet ID instead of bet ID?

Because a user might have multiple bets on the same market. Keeping those bets together reduces competing settlement workers updating the same wallet.

The bucket count is a tuning parameter, not a final production configuration.

### Step 3 — Workers claim available jobs

We can use another PostgreSQL locking mechanism:

```sql
SELECT *
FROM settlement_jobs
WHERE status = 'PENDING'
ORDER BY created_at
LIMIT 1
FOR UPDATE SKIP LOCKED;
```

`SKIP LOCKED` allows workers to skip jobs currently locked by other workers instead of waiting for them.

[PostgreSQL documentation — SKIP LOCKED](https://www.postgresql.org/docs/current/sql-select.html#SQL-FOR-UPDATE-SHARE)

```mermaid
flowchart LR
    W1[Worker 1] --> J1[Job 1]
    W2[Worker 2] --> J2[Job 2]
    W3[Worker 3] --> J3[Job 3]
    W4[Worker 4] --> J4[Job 4]

    J5[Job 5 - Available]
    J6[Job 6 - Available]
```

We apply this mechanism to settlement jobs, not directly to the bets we must eventually settle.

### Step 4 — Process smaller transactional batches

Each worker processes, for example, 50 bets per transaction.

```text
BEGIN

  Claim available settlement job
  Retrieve next 50 bets
  Calculate outcomes
  Register settlements
  Record ledger movements
  Update wallets
  Insert outbox events
  Update checkpoint

COMMIT
```

The checkpoint and financial operations are committed together.

### Step 5 — Recover from failures

Imagine worker 3 crashes after processing 1,000 of its 1,953 bets.

| Job | Total bets | Committed | Remaining |
|---|---:|---:|---:|
| 1 | 1,953 | 1,953 | 0 |
| 2 | 1,953 | 1,953 | 0 |
| 3 | 1,953 | 1,000 | 953 |

Another worker can claim job 3 and resume from the last committed checkpoint.

We also enforce database uniqueness:

```sql
UNIQUE (bet_id, result_revision)
```

This prevents the same result revision from producing duplicate settlement effects when enforced within the financial transaction.

### Advantages

- Reuses our existing infrastructure.
- Financial operations and progress are transactional.
- Straightforward crash recovery.
- Independently scalable workers.
- Fewer database commits than processing bets individually.

### Disadvantages

- Settlement competes with placement for database resources.
- A slow or problematic wallet can delay a batch.
- Requires careful batch size tuning.
- Requires monitoring and management of failed jobs.

---

# Option B — Message queue per bet

We introduce a managed message broker, such as AWS SQS.

Every bet requiring settlement becomes an independent message.

```mermaid
flowchart TD
    R[Market Result] --> P[Settlement Producer]
    P --> Q[Message Queue<br/>500,000 messages]

    Q --> W1[Worker 1]
    Q --> W2[Worker 2]
    Q --> W3[Worker 3]
    Q --> W4[Worker N]

    W1 --> DB[(PostgreSQL)]
    W2 --> DB
    W3 --> DB
    W4 --> DB

    Q --> DLQ[Dead Letter Queue]
```

An example message:

```json
{
  "bet_id": "bet-123",
  "market_id": 100,
  "result_revision": 1,
  "settlement_run_id": "run-789"
}
```

Workers consume messages and settle each bet.

### Advantages

- Fine-grained failure isolation.
- Independent retry per bet.
- Natural worker autoscaling based on backlog.
- A failed bet doesn't necessarily delay other bets.

### Disadvantages

- Up to 500,000 messages per market revision.
- Additional infrastructure and operational costs.
- Requires guarantees that every eligible bet was successfully dispatched.
- Duplicate message delivery still requires database idempotency.
- Determining whether the entire market has finished becomes more complicated.
- The database remains responsible for all financial writes.

The last point is particularly important: **introducing a queue does not eliminate the database bottleneck.**

---

# Option C — Single database transaction per market

We could attempt to settle the entire market using bulk SQL operations.

```sql
BEGIN;

-- Calculate all payouts
-- Register all settlement records
-- Update all affected wallets
-- Insert all ledger entries
-- Generate all outgoing events

COMMIT;
```

### Advantages

- Potentially efficient bulk operations.
- Simple all-or-nothing financial visibility.
- No distributed job coordination.

### Disadvantages

- Potentially hundreds of thousands of wallet locks.
- Significant impact on concurrent placements and withdrawals.
- Expensive transaction rollback.
- No durable partial progress.
- One failure could require restarting the entire settlement.

I would reject this option for our workload.

We need atomicity for financial movements, but **the brief does not require all 500,000 users to receive their settlements simultaneously**.

That distinction allows us to use smaller transactions.

---

# 3. Comparison

| Criteria | A. Database batches | B. Queue per bet | C. Single transaction |
|---|---|---|---|
| Additional infrastructure | None | Message broker | None |
| Recovery granularity | Batch | Individual bet | Entire market |
| Financial consistency | Strong | Strong with idempotency | Strong |
| Worker scaling | Good | Excellent | Limited |
| Database contention | Configurable | Configurable | Potentially severe |
| Progress tracking | Straightforward | More complex | No partial progress |
| Operational complexity | Medium | Medium–high | Low until failure |
| Fit for six engineers | Excellent | Good | Poor |

# 4. Estimated performance

Let's evaluate Option A with an initial hypothesis.

| Parameter | Initial value |
|---|---:|
| Logical buckets | 256 |
| Bets per transaction | 50 |
| Concurrent batch processors | 8 |
| Assumed average batch cycle | 40 ms |

```text
50 bets / 0.040 seconds = 1,250 bets/s

1,250 × 8 processors = 10,000 bets/s
```

Estimated completion time:

| Progress | Estimated time including startup |
|---|---:|
| 50% | 30 seconds |
| 95% | 52.5 seconds |
| 100% | 55 seconds |

**These are sizing hypotheses, not benchmark results.** The 40 ms batch cycle, wallet contention and actual database capacity must be validated.

# 5. How we will validate this decision

| Test | Expected outcome |
|---|---|
| Duplicate result delivery | No duplicate payments |
| Worker crashes before commit | Batch rolls back |
| Worker crashes after commit | Resume from committed checkpoint |
| Multiple workers claim jobs | No simultaneous ownership of the same job |
| One problematic bet | Other buckets continue processing |
| Same user has multiple winning bets | Correct accumulated balance |
| All available jobs temporarily locked | Market is not incorrectly marked complete |
| 500,000 bets during placement burst | Verify both settlement and placement SLOs |

I've drafted [ADR 04 — Settlement architecture](./docs/decisions/04-settlement.md), updated the [capacity calculations](./docs/operations.md) and added [validation scenarios](./specs/implementation.md).

## Key Learnings:

1. Settlement requires atomic financial effects per bet, not necessarily atomic processing of an entire market.
2. A durable checkpoint committed alongside financial changes simplifies crash recovery.
3. Parallelism must be bounded by database capacity, not just available compute.

---

**My recommendation is Option A — PostgreSQL-backed jobs with bounded transactional batches.**

However, there is also a hybrid architecture worth exploring: using a message queue to distribute **batches rather than individual bets**, while keeping PostgreSQL as the authoritative progress tracker.

Before we commit to a decision, I'd like to hear your thoughts. Do you prefer keeping settlement coordination inside PostgreSQL, or would you like to explore the queue-based and hybrid alternatives in more depth?

> I like the idea of the hybrid approach. Let's explore how it would work using SQS to distribute batches and PostgreSQL to track progress. What would be the tradeoffs compared to option A?

<details><summary>1 previous message</summary>

> I’ll compare the two designs using the same financial transactions and worker limits. That will show what SQS changes in dispatch and crash recovery, without giving it credit for database work both options still have to do.
</details>

# Option D — Hybrid settlement architecture

**SQS distributes the workload. PostgreSQL guarantees financial correctness and tracks progress.**

I particularly like this alternative because it separates workload distribution from financial processing without introducing distributed financial transactions.

However, we need to be careful not to introduce SQS simply because we expect queues to improve scalability. Let's evaluate what it actually solves.

## 1. Architecture

We maintain our existing modular monolith and independently scalable settlement workers.

```mermaid
flowchart TD
    RP[Results Provider] --> RH[Result Handler]

    RH --> PG[(PostgreSQL)]

    PG --> OP[Outbox Publisher]
    OP --> SQS[Amazon SQS Standard]

    SQS --> W1[Settlement Worker 1]
    SQS --> W2[Settlement Worker 2]
    SQS --> W3[Settlement Worker N]

    W1 --> PG
    W2 --> PG
    W3 --> PG

    SQS --> DLQ[Dead Letter Queue]
```

We are introducing two infrastructure components:

- An SQS Standard queue for settlement jobs.
- A dead-letter queue (DLQ) for repeatedly failing jobs.

We don't need another application or codebase.

## 2. How would it work?

### Step 1 — Receive the market result

The results provider publishes:

```json
{
  "event_id": "result-789",
  "market_id": 100,
  "revision": 1,
  "winning_selection": "MEXICO"
}
```

Our application authenticates the result, closes the market and creates a durable settlement run, as previously discussed.

### Step 2 — Divide the market into jobs

Instead of publishing 500,000 messages, we divide the workload into 256 logical buckets.

```text
500,000 bets / 256 buckets ≈ 1,953 bets per bucket
```

Each bucket becomes a settlement job.

#### PostgreSQL — `settlement_jobs`

| Job ID | Market | Revision | Bucket | Status | Processed |
|---|---:|---:|---:|---|---:|
| job-001 | 100 | 1 | 0 | PENDING | 0 |
| job-002 | 100 | 1 | 1 | PENDING | 0 |
| job-003 | 100 | 1 | 2 | PENDING | 0 |
| ... | ... | ... | ... | ... | ... |
| job-256 | 100 | 1 | 255 | PENDING | 0 |

Each job also maintains a cursor identifying the last committed wallet and bet.

### Step 3 — Publish the jobs to SQS

Each message contains only a reference to the job.

```json
{
  "run_id": "run-789",
  "job_id": "job-001"
}
```

Notice what we are **not** including:

- User personal information.
- Wallet balances.
- Payout amounts.
- Complete bet records.
- Financial instructions.

The worker retrieves authoritative information from PostgreSQL.

This reduces payload size and limits the sensitive information exposed through the messaging infrastructure.

### Step 4 — Workers consume jobs

```mermaid
flowchart LR
    subgraph Queue[Amazon SQS]
        J1[Job 001]
        J2[Job 002]
        J3[Job 003]
        J4[Job 004]
        J5[Job 005]
    end

    J1 --> W1[Worker 1]
    J2 --> W2[Worker 2]
    J3 --> W3[Worker 3]

    W1 --> DB[(PostgreSQL)]
    W2 --> DB
    W3 --> DB
```

Each worker receives a job and starts processing its assigned bucket.

This is where we introduce an important distinction.

## 3. Message size vs. transaction size

I would **not** process all 1,953 bets belonging to a job in a single transaction.

Instead, we have three levels:

| Level | Size | Responsibility |
|---|---:|---|
| Settlement run | 500,000 bets | Complete market |
| SQS job | ~1,953 bets | Work distribution |
| Database transaction | 50 bets | Financial consistency and recovery |

```mermaid
flowchart TD
    M[Market: 500,000 bets]

    M --> J1[Job 1]
    M --> J2[Job 2]
    M --> J3[Job 256]

    J1 --> B1[Batch 1: 50 bets]
    J1 --> B2[Batch 2: 50 bets]
    J1 --> B3[Batch 3: 50 bets]
    J1 --> BN[Remaining batches]
```

Each job would require approximately 40 database transactions.

A worker processes each batch independently:

```text
BEGIN

  Lock settlement job by ID
  Validate active result revision
  Read last committed cursor
  Retrieve next 50 bets
  Calculate outcomes
  Register settlement records
  Update wallets
  Record financial movements
  Generate outbox events
  Advance cursor

COMMIT
```

When all batches belonging to that job have been processed, the worker marks the job as completed and deletes the SQS message.

**We never keep a database transaction open for the entire lifetime of an SQS message.**

---

# 4. How do we guarantee message delivery?

There is a potential problem with the following implementation:

```go
createSettlementJobs()
publishJobsToSQS()
```

What happens if the application crashes between those operations?

We have created 256 jobs in PostgreSQL, but none of them reached SQS.

This is known as the **dual-write problem**.

## Solution — Transactional Outbox pattern

We already proposed the Outbox pattern for downstream events. We can reuse the same mechanism for settlement dispatch.

```mermaid
sequenceDiagram
    participant H as Settlement Planner
    participant DB as PostgreSQL
    participant P as Outbox Publisher
    participant Q as SQS

    H->>DB: BEGIN
    H->>DB: Insert 256 settlement jobs
    H->>DB: Insert 256 outbox records
    H->>DB: COMMIT

    P->>DB: Retrieve unpublished records
    P->>Q: Publish settlement jobs
    Q-->>P: Acknowledged
    P->>DB: Mark records as published
```

If the publisher dies, the unpublished records remain available for recovery.

If it crashes after publishing but before marking a record as published, the message might be duplicated. Our workers must tolerate that.

[AWS — Transactional Outbox pattern](https://docs.aws.amazon.com/prescriptive-guidance/latest/cloud-design-patterns/transactional-outbox.html)

---

# 5. What happens if a worker crashes?

Let's imagine worker 2 is processing a job containing 1,953 bets.

It has successfully committed 1,000 settlements when the process crashes.

### PostgreSQL state

| Job | Total | Completed | Remaining |
|---|---:|---:|---:|
| job-002 | 1,953 | 1,000 | 953 |

### SQS behavior

When a worker receives an SQS message, it becomes temporarily invisible to other consumers. This period is called the **visibility timeout**.

If the worker doesn't successfully delete the message before that timeout expires, it becomes eligible for delivery again.

```mermaid
sequenceDiagram
    participant Q as SQS
    participant W1 as Worker 1
    participant DB as PostgreSQL
    participant W2 as Worker 2

    Q->>W1: Deliver job-002
    W1->>DB: Process first 500 bets
    W1->>DB: Process next 500 bets

    Note over W1: Worker crashes

    Note over Q: Visibility timeout expires

    Q->>W2: Redeliver job-002
    W2->>DB: Retrieve committed cursor
    DB-->>W2: 1,000 already processed

    W2->>DB: Process remaining 953 bets
    W2->>DB: Mark job completed
    W2->>Q: Delete message
```

We should configure visibility timeouts according to measured processing times and extend them while workers are making progress.

[AWS — SQS visibility timeout](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html)

### What if two workers receive the same message?

SQS Standard provides at-least-once delivery, meaning duplicate messages are possible.

We implement three layers of protection:

| Protection | Responsibility |
|---|---|
| Job row lock | Prevent concurrent processing of the same checkpoint |
| Transactional cursor | Resume from committed progress |
| Unique `(bet_id, result_revision)` | Prevent duplicate financial effects |

A duplicate message for a completed job results in a no-op.

We are guaranteeing **exactly-once financial effects, not exactly-once message delivery**.

---

# 6. SQS Standard vs. FIFO

We also need to decide which type of queue to use.

| Characteristic | Standard | FIFO |
|---|---|---|
| Message ordering | Best effort | Ordered within message groups |
| Duplicate handling | Consumer responsibility | Broker deduplication plus consumer safeguards |
| Parallel processing | Flexible | Dependent on message groups |
| Operational constraints | Fewer | Additional ordering considerations |
| Suitability | High | Depends on required ordering |

I would choose **SQS Standard**.

Why? Because we don't need bucket 1 to be processed before bucket 2. They are independent jobs.

Result revisions, however, must be controlled through PostgreSQL. We should not rely on the queue to determine which market result is authoritative.

[AWS — SQS Standard queues](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/standard-queues.html)

---

# 7. Autoscaling and backpressure

This is one of the most attractive aspects of the hybrid approach.

We could configure our ECS settlement service to scale using:

- Available SQS messages.
- Age of the oldest message.
- Remaining settlement workload in PostgreSQL.
- Time remaining before settlement deadlines.
- Database resource utilization.

```mermaid
flowchart TD
    Q[SQS Backlog] --> AS[Scaling Policy]
    D[Database Headroom] --> AS
    T[Settlement Deadline] --> AS

    AS --> ECS[ECS Settlement Workers]

    ECS --> W1[Worker 1]
    ECS --> W2[Worker 2]
    ECS --> W3[Worker N]

    W1 --> DB[(PostgreSQL)]
    W2 --> DB
    W3 --> DB
```

However, **we cannot blindly scale based on queue depth**.

Imagine PostgreSQL is already saturated. Starting another 100 workers could make the situation worse and affect our placement availability.

We need:

- Maximum worker concurrency.
- Dedicated database connection budgets.
- Bounded transaction sizes.
- Prewarmed capacity during live events.
- Alerts when projected completion exceeds the deadline.

SQS metrics are also approximate, so PostgreSQL remains authoritative for actual completion. [AWS — SQS CloudWatch metrics](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-available-cloudwatch-metrics.html)

---

# 8. What would be the tradeoffs compared to Option A?

This is the most important part of the discussion.

| Dimension | Option A — PostgreSQL only | Option D — Hybrid SQS |
|---|---|---|
| Work distribution | Workers query PostgreSQL | SQS distributes job references |
| Progress tracking | PostgreSQL | PostgreSQL |
| Financial consistency | PostgreSQL | PostgreSQL |
| Idle polling | Database queries | SQS long polling |
| Worker recovery | Database lock release | Message redelivery and checkpoint |
| Burst buffering | Durable job table | Managed queue |
| Autoscaling | Custom database metrics | SQS metrics plus database metrics |
| Additional infrastructure | None | SQS and DLQ |
| Additional failure modes | Fewer | Publisher, delivery and visibility failures |
| Initial dispatch latency | Lower | Additional messaging step |
| Operational complexity | Lower | Moderate |
| Financial database writes | Same | Same |

## Estimated workload comparison

For a market containing 500,000 bets:

| Operation | Option A | Option D |
|---|---:|---:|
| Settlement jobs | 256 | 256 |
| Financial outcomes | 500,000 | 500,000 |
| Financial batch transactions | ~10,240 | ~10,240 |
| SQS work messages | 0 | 256 |
| Additional dispatch outbox records | 0 | 256 |
| Job acquisition and checkpoint operations | Required | Required |

The hybrid approach removes the need for every idle worker to continuously search PostgreSQL for available jobs.

However, it doesn't eliminate database coordination. Workers must still lock specific jobs and persist checkpoints, and the publisher must retrieve outbox records.

**This is why we should not automatically assume that SQS will improve our settlement throughput.**

## 9. Where each option performs better

### Option A is better when:

- We want the simplest possible architecture.
- Job dispatch is not a measurable bottleneck.
- We want immediate recovery when PostgreSQL releases a failed worker's transaction.
- We prioritize minimizing external dependencies.
- Our six engineers want fewer infrastructure components to operate.

### Option D is better when:

- Work arrives in highly variable bursts.
- Multiple markets frequently resolve simultaneously.
- We want managed buffering and message redelivery.
- Worker scheduling and operational visibility become more important.
- Database job discovery becomes a measurable source of contention.
- We expect settlement processing to evolve independently.

---

# 10. My recommendation

For this challenge, I would consider both approaches production-worthy.

My preference remains slightly toward **Option A as the simpler baseline**, but I see a strong argument for Option D given our live-event traffic, independent workload scaling requirements and expected future growth.

If we choose Option D, I would define the following architecture:

| Component | Selected approach |
|---|---|
| Queue | Amazon SQS Standard |
| Dead-letter handling | Dedicated SQS DLQ |
| Work distribution | One message per wallet bucket |
| Financial authority | PostgreSQL |
| Progress tracking | PostgreSQL transactional checkpoints |
| Reliable dispatch | Transactional Outbox |
| Message consumption | Idempotent Go workers |
| Initial bucket count | 256 |
| Initial transaction size | 50 bets |
| Scaling | Bounded ECS autoscaling |
| Completion verification | Database reconciliation |

The bucket count and transaction size remain hypotheses to validate.

I've updated the [proposed ADR 04](./docs/decisions/04-settlement.md) and [validation specifications](./specs/implementation.md) to include the hybrid alternative and its failure scenarios.

## Key Learnings:

1. SQS should distribute work, not own financial state.
2. Message granularity and database transaction granularity should be independent.
3. SQS improves workload distribution capabilities but introduces additional recovery and operational responsibilities.
4. A queue cannot compensate for insufficient database write capacity.

---

**There is one more scenario I would like us to consider before choosing.**

The brief specifies 500,000 bets on a popular market, but it doesn't specify how many markets can resolve simultaneously.

Imagine a football match finishes and triggers settlement for:

- Match winner.
- Total goals.
- Both teams to score.
- Individual player markets.
- Corner markets.
- Other related selections.

We could suddenly have millions of bets awaiting settlement.

That strengthens the argument for managed workload buffering with SQS, although we would still need enough database capacity to meet the deadlines.

**Would you prefer to adopt the hybrid approach now, or keep Option A as our initial implementation and document SQS as a future evolution?**

> Let's go with the hybrid approach, I think the scenario of multiple markets closing at the same time is very realistic. Please log this decision and let's move to corrections.

<details><summary>1 previous message</summary>

> I’ll mark the hybrid approach accepted and update the capacity model for simultaneous closes. For corrections, I’ll separate two questions: how to calculate the right adjustment, and who covers a shortfall if the user has already withdrawn the money.
</details>

## ✅ Decision 04 — Hybrid settlement accepted

| Component | Decision |
|---|---|
| Work distribution | Amazon SQS Standard |
| Financial authority | PostgreSQL |
| Progress tracking | Transactional checkpoints |
| Reliable dispatch | Transactional Outbox |
| Failure recovery | Message redelivery, idempotency and DLQ |
| Scaling | Independent, bounded settlement workers |
| Initial configuration | 256 buckets, 50 bets per transaction |

I've also updated our capacity assumptions to account for multiple markets closing simultaneously.

For example, three markets containing 500,000, 100,000 and 100,000 bets would require approximately **12,091 settlements/s**, assuming five seconds of initial processing overhead. Our previous 10,000/s target would be insufficient.

Updated [ADR 04](./docs/decisions/04-settlement.md), [architecture](./docs/architecture.md), [data and events](./docs/data-and-events.md), [operations](./docs/operations.md) and [validation specifications](./specs/implementation.md).

---

# Decision 05 — Result corrections

This is probably the most sensitive business decision in the entire challenge because it introduces a conflict between **financial correctness, customer experience and financial exposure**.

The brief explicitly asks us to handle corrections after winners have already been paid.

I would divide this decision into three problems:

| Gate | Problem |
|---|---|
| 05A | How do we handle duplicate and out-of-order results? |
| 05B | How do we financially correct previously settled bets? |
| 05C | What happens when the user has already spent or withdrawn the money? |

# 05A — Duplicate and out-of-order results

Let's assume a football match between Mexico and Argentina.

The results provider initially announces Mexico as the winner. Later, it corrects the result.

We should require the provider to supply versioned result snapshots.

### Initial result

```json
{
  "event_id": "evt-001",
  "market_id": 100,
  "revision": 1,
  "winner": "MEXICO"
}
```

### Corrected result

```json
{
  "event_id": "evt-002",
  "market_id": 100,
  "revision": 2,
  "winner": "ARGENTINA"
}
```

The important field here is `revision`.

We should not rely on delivery order or event timestamps to determine which result is authoritative.

## Option A — Process results in revision order

If revision 3 arrives before revision 2, we wait for revision 2.

```text
Revision 1 → Process
Revision 3 → Wait
Revision 2 → Process
Revision 3 → Process
```

**Advantages**
- Every intermediate result is applied.
- Straightforward historical processing.

**Disadvantages**
- Missing revisions can block settlement.
- Unnecessary financial movements.
- Potential violation of settlement deadlines.

## Option B — Latest authoritative snapshot wins

Every revision contains the complete market outcome.

```text
Revision 1 → Process
Revision 3 → Process
Revision 2 → Record as stale; do not apply
```

**Advantages**
- No dependency on missing intermediate revisions.
- Fewer unnecessary financial adjustments.
- Better suited to out-of-order delivery.

**Disadvantages**
- Requires the provider to supply complete snapshots rather than incremental changes.
- Requires careful version tracking and concurrency control.

### My recommendation: Option B

We would handle incoming results as follows:

| Current revision | Incoming revision | Action |
|---:|---:|---|
| None | 1 | Initial settlement |
| 1 | 1, identical | Ignore duplicate |
| 1 | 1, different content | Quarantine and alert |
| 1 | 2 | Apply correction |
| 3 | 2 | Record stale event without applying it |
| 1 | 4 | Apply latest complete snapshot |

We retain the received evidence for auditing, including duplicates and obsolete revisions.

---

# 05B — Financial correction strategy

Imagine a user places the following bet:

- Initial wallet balance: **$100**
- Stake: **$100**
- Odds: **2.00**
- Selection: Mexico wins.

### Initial financial lifecycle

| Operation | Movement | Available balance |
|---|---:|---:|
| Deposit | +$100 | $100 |
| Bet placement | −$100 | $0 |
| Settlement — WON | +$200 | $200 |

Later, the provider corrects the result. Mexico actually lost.

What should we do?

## Option A — Modify the original settlement

We update the previous settlement record and recalculate the balance.

**I would reject this immediately.**

It conflicts with the immutable audit requirement and makes it difficult to explain historical financial movements.

## Option B — Reverse and resettle

We create a new financial operation reversing the previous payout, then apply the new outcome.

For example, if a winning bet becomes void:

| Operation | Movement | Balance |
|---|---:|---:|
| Winning payout | +$200 | $200 |
| Reverse winning payout | −$200 | $0 |
| Refund voided stake | +$100 | $100 |

**Advantages**
- Explicit historical reversal.
- Easy to understand from an accounting perspective.
- Preserves previous records.

**Disadvantages**
- More financial entries.
- Additional processing.
- Reversal and replacement must be atomic to avoid intermediate inconsistencies.

## Option C — Compensating entries using the financial difference

Instead of reversing everything and recalculating from scratch, we calculate the difference between the previous and corrected entitlement.

```text
Adjustment = New entitlement − Previous entitlement
```

For a $100 stake at odds of 2.00:

| Previous outcome | Corrected outcome | Previous entitlement | New entitlement | Adjustment |
|---|---|---:|---:|---:|
| WON | LOST | $200 | $0 | −$200 |
| LOST | WON | $0 | $200 | +$200 |
| WON | VOID | $200 | $100 | −$100 |
| LOST | VOID | $0 | $100 | +$100 |
| VOID | WON | $100 | $200 | +$100 |
| WON | WON | $200 | $200 | $0 |

The original settlement remains immutable. We append a correction referencing it.

### Example of multiple corrections

```mermaid
flowchart LR
    A[Revision 1<br/>WON<br/>+$200] --> B[Revision 2<br/>VOID<br/>-$100]
    B --> C[Revision 3<br/>LOST<br/>-$100]
    C --> D[Revision 4<br/>WON<br/>+$200]
```

Each revision changes only the difference from the last applied financial entitlement.

### Advantages

- Immutable financial history.
- Fewer compensating movements.
- Naturally supports multiple corrections.
- Easy reconciliation between current entitlement and accumulated adjustments.

### Disadvantages

- Requires accurate historical entitlement tracking.
- More complex when a previous adjustment could not be fully recovered.

**My recommendation is Option C.**

---

# 05C — What if the user already withdrew the money?

This is the real challenge.

Imagine the following sequence:

| Operation | Movement | Balance |
|---|---:|---:|
| Deposit | +$100 | $100 |
| Bet placement | −$100 | $0 |
| Winning payout | +$200 | $200 |
| Withdrawal | −$150 | $50 |
| Correction — LOST | −$200 | **−$150** |

We need to reverse $200, but the user only has $50 available.

Our previous financial decision explicitly prevents negative available balances.

What should happen?

## Option A — Immediate settlement with shortfall tracking

We recover available funds where authorized and record the remaining shortfall separately.

```mermaid
flowchart TD
    A[Correction requires $200] --> B{Available funds sufficient?}

    B -->|Yes| C[Apply financial adjustment]
    B -->|No| D[Recover permitted available funds]

    D --> E[Record remaining shortfall]
    E --> F[Risk and operational review]
```

The wallet could look like:

```json
{
  "available_balance": 0,
  "outstanding_shortfall": 15000,
  "currency": "MXN",
  "status": "UNDER_REVIEW"
}
```

The platform accounts for the unrecovered $150 separately rather than pretending that the money was recovered.

We could potentially restrict additional withdrawals or betting pending review, subject to approved business and regulatory rules.

**Advantages**

- Immediate availability of winnings.
- Maintains nonnegative available balances.
- Financial exposure is visible and auditable.
- Supports controlled operational recovery.

**Disadvantages**

- Potential financial losses.
- Requires additional business policies.
- More complicated customer support and reconciliation.
- Recovery rights cannot be assumed.

## Option B — Settlement with a finality window

Instead of making winnings immediately available, we introduce a pending balance.

```json
{
  "available_balance": 0,
  "pending_winnings": 20000,
  "currency": "MXN"
}
```

```mermaid
flowchart LR
    A[Result received] --> B[Pending winnings]
    B --> C{Result final?}

    C -->|Correction| D[Recalculate entitlement]
    C -->|Confirmed| E[Release winnings]
```

We settle the bet immediately, but the winnings remain unavailable until the result reaches finality.

**Advantages**

- Reduces financial exposure.
- Corrections before release are considerably easier.
- Reduces the need for customer debt management.

**Disadvantages**

- Worse customer experience.
- Requires a reliable finality signal or an agreed risk window.
- Could conflict with the challenge's settlement requirements.
- Corrections can still happen after release unless finality is guaranteed.

## Option C — Platform absorbs the loss

The platform honors the customer's previously paid winnings and funds the discrepancy itself.

**Advantages**

- Simple customer experience.
- No customer debt recovery.
- No unexpected reduction in available funds.

**Disadvantages**

- Potentially significant financial exposure.
- Creates incentives for opportunistic behavior.
- Requires financial reserves and explicit risk acceptance.

## Comparison

| Criteria | A. Shortfall tracking | B. Pending winnings | C. Platform absorbs |
|---|---|---|---|
| Immediate winnings | Yes | No | Yes |
| Financial exposure | Medium–high | Lower before release | High |
| Customer experience | Mixed | Delayed | Best |
| Recovery complexity | High | Lower before release | Low |
| Settlement SLA compatibility | Strong | Requires clarification | Strong |
| Business policy dependency | High | High | High |

---

# 6. What if a correction arrives during settlement?

There is another scenario we must handle with our hybrid SQS architecture.

Imagine we are settling 500,000 bets:

```text
Revision 1

Settled:     200,000
Remaining:   300,000

Correction arrives: Revision 2
```

We have two alternatives.

### Option A — Finish revision 1, then process revision 2

Simpler implementation, but we knowingly continue paying an obsolete result, increasing financial exposure.

### Option B — Supersede revision 1 at a transaction boundary

```mermaid
flowchart TD
    A[Revision 1 processing] --> B[Revision 2 arrives]
    B --> C[Stop admitting old batches]
    C --> D[Finish active transactions]
    D --> E[Mark revision 1 superseded]
    E --> F[Create revision 2 jobs]

    F --> G[Previously settled bets<br/>Apply difference]
    F --> H[Unsettled bets<br/>Apply correct result]
```

Old SQS messages become obsolete. Workers validate the active revision in PostgreSQL before posting financial movements.

Every bet is evaluated against its own last applied entitlement, which may be zero.

**I recommend Option B**, despite its additional implementation complexity.

---

# 7. Proposed decisions

| Decision | Recommendation |
|---|---|
| Duplicate results | Idempotent processing |
| Out-of-order results | Latest complete authoritative snapshot |
| Financial corrections | Immutable compensating entries using entitlement differences |
| Correction during settlement | Supersede previous revision at transactional boundaries |
| Insufficient available funds | Track unrecovered shortfall separately, subject to recovery policy |

I've drafted [ADR 05 — Result corrections](./docs/decisions/05-corrections.md) and [correction validation scenarios](./specs/implementation.md). These remain proposals.

## Key Learnings:

1. Correcting a bet does not mean restoring a previous wallet balance. Other legitimate financial operations may have occurred.
2. Financial entitlement and actual recovered money are different concepts.
3. A result correction must never erase the original financial history.
4. Correcting a settlement in progress requires coordination with already dispatched SQS jobs.

---

**I would like us to focus first on the business decision regarding withdrawn winnings.**

Would you prefer:

- **A.** Immediate winnings with shortfall tracking and operational review.
- **B.** A temporary finality window before winnings become available.
- **C.** A hybrid strategy where winnings are credited immediately but withdrawals are temporarily restricted until finality.

I'm particularly interested in Option C, although we would still need to address users spending provisional winnings on other bets.

> I believe this is an assumption, personally I think if provider corrects a result is their responsability and the way this should be handled involves stakeholders from different areas like commercial, risk or others. The way I recommend proceed is once bets are settled, allow a window (this could be a param) so we wait until the "winning" bet is confirmed and we can update the balance. Here came the limitation that you have to document in the respective deliverable which is what happen if a bet settled as win, user gets their money <\<still waiting for confirmation>> , we wait for the provider to confirm the result with the window time we were discussing, after that the bet is confirmed as win and users get the money, but after that window the provider correct the information but the user already withdraw the money. As I said I feel this decision needs a more business point of view in order to handle that. Lets move to the next and document this as I requested with my propuse, if you have something to add we work on that

<details><summary>1 previous message</summary>

> I’ll record the confirmation window and the post-withdrawal correction as separate decisions. I’ll also flag the timing conflict: if Draftea means winnings must be spendable within 60 seconds, recording a pending win won’t satisfy that target. Then I’ll open the next gate on balance reads.
</details>

I agree with your reasoning. **The system must handle financial discrepancies safely, but it should not independently determine who is financially responsible for them.** That's a business decision involving Commercial, Risk, Finance, Legal and Product.

## ✅ Decision 05 — Configurable winnings confirmation window

I've documented your proposal with the following lifecycle:

```mermaid
stateDiagram-v2
    [*] --> OPEN
    OPEN --> LOST
    OPEN --> VOID
    OPEN --> PENDING_WIN
    PENDING_WIN --> CONFIRMED_WIN: Window elapsed and provider confirms
    PENDING_WIN --> CORRECTED: Result changes
    CONFIRMED_WIN --> FUNDS_AVAILABLE
    FUNDS_AVAILABLE --> BUSINESS_REVIEW: Late correction
```

Pending winnings cannot be withdrawn or used for additional bets.

### Additional safeguards

I've incorporated three recommendations:

- **Configurable confirmation window:** No hardcoded duration. The applicable policy is recorded alongside each settlement.
- **Missing confirmation:** Expiration of the window alone does not release funds. Missing confirmation triggers reconciliation and operational escalation.
- **Late corrections:** Preserve the original financial history, register the discrepancy and initiate a business review. No automatic customer debt or unauthorized balance deductions.

### Documented business assumption

> We expect the results provider to bear responsibility for erroneous confirmed results, subject to contractual agreements. Commercial, Risk and Finance must determine the recovery mechanism and financial exposure.

### Important limitation

The confirmation window introduces a potential conflict with the challenge requirements.

If the provider takes three minutes to confirm a winning bet, we cannot guarantee that its winnings become available within 60 seconds.

Therefore, we will measure two separate indicators:

| Indicator | Definition |
|---|---|
| Settlement latency | Time until the outcome and pending entitlement are recorded. |
| Funds availability latency | Time until confirmed winnings become spendable. |

We must clarify with Draftea whether provisional settlement satisfies the requested SLA.

Updated [ADR 05](./docs/decisions/05-corrections.md), [assumptions](./docs/assumptions.md), [architecture](./docs/architecture.md), [operations](./docs/operations.md), [data and events](./docs/data-and-events.md) and [validation specifications](./specs/implementation.md).

---

# Round 2 — Completed

| Decision | Selection | Status |
|---|---|---|
| 03 — Odds and closure | Provider authorization + PostgreSQL shared locks | ✅ |
| 04 — Settlement | SQS distribution + PostgreSQL checkpoints | ✅ |
| 05 — Corrections | Configurable confirmation window + business escalation | ✅ |

# Round 3 — Production architecture

Our next decision gates are:

| Gate | Decision |
|---|---|
| 06 | Balance reads, caching and consistency |
| 07 | Event distribution and schema evolution |
| 08 | Security, fraud prevention and withdrawal authorization |

After these, we'll consolidate infrastructure, capacity, observability, disaster recovery and cost estimates into the remaining deliverables.

---

# Decision 06 — Balance reads and caching

This is our highest-volume operation.

## 1. Understanding the workload

The challenge specifies approximately 20 balance reads per bet placed.

| Scenario | Bets/s | Balance reads/s |
|---|---:|---:|
| Quiet weekday | 200 | 4,000 |
| Sustained peak | 4,000 | 80,000 |
| Goal burst | 12,000 | 240,000 |
| 10× sustained peak | 40,000 | 800,000 |

The problem is more complex than simply improving performance.

**We need to distinguish the balance displayed to the user from the balance used to authorize financial operations.**

Regardless of our caching strategy:

- PostgreSQL remains the authority for spending.
- The immutable ledger remains our financial source of truth.
- Cached balances never authorize bets or withdrawals.

## Option A — Read directly from PostgreSQL

```mermaid
flowchart LR
    U[Users] --> API[API replicas]
    API --> DB[(PostgreSQL Writer)]
```

```sql
SELECT available_minor, pending_minor, wallet_seq
FROM wallets
WHERE owner_id = $1
  AND currency = $2;
```

**Advantages**

- Simple architecture.
- No cache invalidation.
- Reads reflect committed database state at query time.
- Minimal infrastructure.

**Disadvantages**

- Up to 240,000 reads/s competing with financial writes.
- Higher database resource consumption.
- Potential impact on placement and settlement latency.
- Shared performance bottleneck.

I would use this as our baseline for performance testing, but I would not assume a single writer can handle the expected mixed workload.

---

## Option B — PostgreSQL read replicas

We separate read traffic from write traffic.

```mermaid
flowchart TD
    API[API replicas]

    API -->|Financial operations| W[(PostgreSQL Writer)]
    API -->|Balance reads| R1[(Read Replica 1)]
    API -->|Balance reads| R2[(Read Replica 2)]

    W -. Replication .-> R1
    W -. Replication .-> R2
```

**Advantages**

- Reduces read pressure on the writer.
- No additional database technology.
- Independently scalable read capacity.
- Existing relational queries remain usable.

**Disadvantages**

- Replication lag.
- Additional database infrastructure cost.
- Potentially stale balances immediately after transactions.

[PostgreSQL replication documentation](https://www.postgresql.org/docs/current/high-availability.html)

### Example of the consistency problem

| Time | Event |
|---|---|
| 0 ms | User has $100 |
| 10 ms | User places a $70 bet |
| 20 ms | Writer commits new balance of $30 |
| 25 ms | User refreshes their balance |
| 30 ms | Replica still returns $100 |
| 80 ms | Replica receives the update |

The user temporarily sees an incorrect balance.

We won't lose money because the next financial operation checks the writer, but the experience is confusing and may damage user trust.

---

## Option C — Versioned cache using Redis or Valkey

We introduce a distributed cache, potentially using Amazon ElastiCache.

```mermaid
flowchart TD
    U[Users] --> API[API replicas]
    API -->|Read balance| C[(Distributed Cache)]
    API -->|Financial transactions| DB[(PostgreSQL)]
    DB --> O[Transactional Outbox]
    O --> P[Event Publisher]
    P -->|Balance updates| C
    API -. Cache miss .-> DB
```

Each wallet has a monotonically increasing version.

Example cache key:

```text
wallet:{wallet_id}:MXN
```

Example cached value:

```json
{
  "available_minor": 3000,
  "pending_minor": 20000,
  "currency": "MXN",
  "version": 42,
  "updated_at": "2026-12-14T15:00:00Z"
}
```

Every visible wallet change increments the version.

### Why versioning matters

Imagine two events arrive out of order.

| Event | Version | Balance |
|---|---:|---:|
| Bet placed | 41 | $30 |
| Deposit confirmed | 42 | $130 |

The cache receives version 42 first, followed by version 41.

Without version checking, we could overwrite the $130 balance with $30.

Our cache update must atomically enforce:

```text
Incoming version > Cached version
```

Otherwise, the update is discarded.

**Advantages**

- Highly scalable repeated reads.
- Reduces database traffic.
- Independent cache capacity.
- Compatible with our existing outbox architecture.

**Disadvantages**

- Additional infrastructure and operational complexity.
- Cache invalidation and stale data risks.
- Cache outages can produce sudden database load.
- Requires careful handling of sensitive financial information.

### Potential impact on database traffic

Assuming 240,000 reads/s:

| Cache hit rate | Remaining database reads/s |
|---|---:|
| 80% | 48,000 |
| 90% | 24,000 |
| 95% | 12,000 |
| 99% | 2,400 |

These are hypothetical calculations. We must measure actual hit rates.

---

# 2. My recommendation — Option C with read-your-writes consistency

I would introduce a versioned cache, but address one of its main limitations: users seeing their previous balance immediately after completing a transaction.

The placement response should include the committed wallet snapshot.

```json
{
  "bet_id": "bet-123",
  "status": "ACCEPTED",
  "wallet": {
    "available_minor": 3000,
    "pending_minor": 0,
    "currency": "MXN",
    "version": 42
  }
}
```

The client can immediately display the new balance.

On subsequent requests, the backend can enforce a trusted minimum wallet version.

```mermaid
flowchart TD
    A[Balance request] --> B[Read cache]
    B --> C{Cache available?}

    C -->|No| D[Read PostgreSQL writer]
    C -->|Yes| E{Version and freshness valid?}

    E -->|Yes| F[Return cached balance]
    E -->|No| D

    D --> G[Refresh cache safely]
    G --> H[Return current balance]
```

For example:

```text
Required wallet version: 42
Cached wallet version:   41

Result: Bypass cache and retrieve authoritative balance.
```

We would also rate-limit and consolidate fallback requests to prevent a cache failure from overwhelming PostgreSQL.

If we cannot provide a sufficiently fresh balance, I would prefer returning a temporary unavailability response rather than presenting incorrect funds as current.

## Comparison

| Criteria | A. Writer | B. Read replicas | C. Versioned cache |
|---|---|---|---|
| Read performance | Database-dependent | High | Very high potential |
| Freshness | Current committed state | Replication-dependent | Cache update-dependent |
| Operational complexity | Low | Medium | Medium–high |
| Writer protection | Low | High | High with sufficient hit rate |
| Read-your-writes | Native on writer | Requires coordination | Version-based coordination |
| Additional technology | None | None | Redis or Valkey |

I've drafted [ADR 06 — Balance reads](./docs/decisions/06-balance-reads.md) as a proposal.

## Key Learnings:

1. Caching balances must never compromise financial authorization.
2. Versioning protects against out-of-order updates, but does not guarantee freshness by itself.
3. The pending winnings decision requires us to distinguish pending and available balances throughout the system.

---

**Before choosing our caching technology, I'd like to establish our consistency requirement.**

Imagine the user has two devices: a mobile phone and a laptop. They place a bet on their phone and immediately refresh their balance on their laptop.

Which behavior would you expect?

- **A. Strong consistency:** Both devices must immediately see the committed balance.
- **B. Read-your-writes consistency:** The phone must immediately see the updated balance, but the laptop can experience a short delay.
- **C. Bounded eventual consistency:** Both devices can experience a small, explicitly defined delay.

My recommendation is **B**, provided we establish a strict freshness limit for other sessions and keep every financial authorization on PostgreSQL.

> I like the versioned cache, I agree that balance view could be cached with a lit delay and when user request a bet the source of truth is the database itself. In the case you mentioned regarding the user with phone and laptop is covered in my opinion. As a user I am aware I have 100 in my balance, I place a bet for 20 and my balance now is 80 I won't expect see in my other session (laptop) the updated balance rigth away as I was aware of the operation. If I tried to place a bet for 100 the system must reject as it has the updated balance. Now what happen if the process of settlement decide a win o void, there is going to be a entry on my ledger meaning my balance will add an amount in that case when requesting my balance should appear inmediatly, how we handle this scenerio.

<details><summary>1 previous message</summary>

> I’ll record the versioned cache as agreed and separate two cases: a background balance display and a user explicitly asking for the latest balance. The important test is whether that request sees a committed refund even if the cache update hasn’t arrived yet.
</details>

That's a very good distinction. We have two different types of balance changes:

- **User-initiated operations:** The user knows they placed a bet or requested a withdrawal.
- **System-initiated operations:** The user doesn't necessarily know that a bet was settled, voided or corrected.

The second scenario requires a slightly different consistency strategy.

# 1. The problem with asynchronous cache updates

Let's take your example.

| Operation | PostgreSQL | Cache | Version |
|---|---:|---:|---|
| Initial balance | $100 | $100 | 1 |
| User places $20 bet | $80 | $80 | 2 |
| Bet is voided | $100 | $80 | 3 |
| Cache receives update | $100 | $100 | 3 |

Between the third and fourth operations, the user could request their balance and receive $80 instead of $100.

```mermaid
sequenceDiagram
    participant S as Settlement
    participant DB as PostgreSQL
    participant C as Cache
    participant U as User

    S->>DB: Refund $20
    DB-->>S: Commit successful

    U->>C: Request balance
    C-->>U: $80 (stale)

    DB-->>C: Asynchronous update via outbox
    Note over C: Balance now $100
```

**Versioning alone does not solve this problem.**

The cache knows it has version 2, but it doesn't necessarily know that version 3 already exists.

# 2. Option A — Update the cache immediately after settlement

Once the settlement transaction commits, the worker updates the cache directly.

```mermaid
sequenceDiagram
    participant S as Settlement
    participant DB as PostgreSQL
    participant C as Cache

    S->>DB: Commit refund and ledger entries
    DB-->>S: Balance $100, version 3
    S->>C: Update balance if version is newer
    C-->>S: Updated
```

### Advantages

- Minimizes the stale-data window.
- Users receive updated cached balances quickly.
- Reduces subsequent database reads.

### Disadvantages

- Additional network operation for settlement workers.
- Cache failures could increase settlement processing time.
- If the worker crashes after committing but before updating the cache, stale data remains.
- Does not completely eliminate the inconsistency window.

We could retain our transactional outbox as a recovery mechanism.

However, I would not make financial settlement success dependent on cache availability.

# 3. Option B — Event-driven cache updates with real-time notifications

Every financial operation generates a balance-change event as part of our transactional outbox.

```mermaid
flowchart TD
    S[Settlement Worker] --> PG[(PostgreSQL)]
    PG --> O[Transactional Outbox]
    O --> P[Event Publisher]

    P --> C[Cache Updater]
    P --> N[Notification System]

    C --> R[(Versioned Cache)]
    N --> U[Active User Sessions]
```

An internal event could look like:

```json
{
  "event_id": "evt-123",
  "type": "WalletBalanceChanged",
  "wallet_id": "wallet-100",
  "version": 3,
  "available_minor": 10000,
  "pending_minor": 0,
  "currency": "MXN",
  "reason": "BET_VOIDED"
}
```

The cache updater replaces the previous snapshot if the incoming version is newer.

The notification system can inform connected sessions through WebSockets or Server-Sent Events.

```json
{
  "type": "BALANCE_UPDATED",
  "version": 3
}
```

When the client receives this notification, it requests a balance that must be at least version 3.

### What if the notification arrives before the cache update?

```mermaid
flowchart TD
    A[Notification received: version 3] --> B[Request balance]
    B --> C{Cached version >= 3?}

    C -->|Yes| D[Return cached balance]
    C -->|No| E[Read PostgreSQL writer]

    E --> F[Refresh cache]
    F --> G[Return updated balance]
```

This solves the situation where we notify a user that they have won but still display their previous balance.

### Limitation

What happens if the user requests their balance **before receiving the notification**?

We still have a window in which stale data can be returned.

That's why I would introduce another mechanism.

# 4. Option C — Different consistency levels depending on the operation

**This is my recommendation**, combined with Option B.

Not all balance requests require the same consistency guarantees.

| Scenario | Data source | Consistency |
|---|---|---|
| Balance displayed in application header | Cache | Bounded eventual |
| Background balance refresh | Cache | Bounded eventual |
| User explicitly opens their wallet | PostgreSQL writer | Current committed state |
| User manually refreshes wallet | PostgreSQL writer | Current committed state |
| User receives settlement notification | Version-validated cache or writer | At least notified version |
| User places bet | PostgreSQL writer | Transactional |
| User requests withdrawal | PostgreSQL writer | Transactional |
| Successful placement response | Committed transaction result | Read-your-writes |

This is a form of **selective strong consistency**.

We use caching where temporary staleness is acceptable and authoritative database reads where freshness matters.

A fresh PostgreSQL writer query will see transactions committed before that query begins. [PostgreSQL Read Committed documentation](https://www.postgresql.org/docs/current/transaction-iso.html#XACT-READ-COMMITTED)

## 5. How would this work with our winning confirmation window?

Consider a $20 bet at odds of 2.00.

| Operation | Available | Pending winnings | Version |
|---|---:|---:|---:|
| Initial balance | $100 | $0 | 1 |
| Bet accepted | $80 | $0 | 2 |
| Settlement — provisional win | $80 | $40 | 3 |
| Provider confirmation and window elapsed | $120 | $0 | 4 |

Each transition generates a new wallet version and balance-change event.

If the user explicitly opens their wallet immediately after provisional settlement, they receive:

```json
{
  "available_minor": 8000,
  "pending_minor": 4000,
  "currency": "MXN",
  "version": 3
}
```

After confirmation and release:

```json
{
  "available_minor": 12000,
  "pending_minor": 0,
  "currency": "MXN",
  "version": 4
}
```

For a voided bet, the stake is refunded directly to the available balance, returning it to $100.

# 6. Performance implications

The tradeoff of Option C is that we reintroduce some database reads.

Assuming our peak of 240,000 balance requests per second:

| Explicit wallet requests | Direct database reads/s |
|---:|---:|
| 1% | 2,400 |
| 2% | 4,800 |
| 5% | 12,000 |
| 10% | 24,000 |

These figures exclude cache misses and other fallback requests.

We need to validate how frequently users explicitly consult their wallets versus how frequently the application displays balances automatically.

We should also introduce:

- Rate limiting for explicit refreshes.
- Dedicated database connection budgets for reads.
- Short cache expiration policies.
- Protection against cache stampedes.
- Monitoring of cache propagation delay.

An unavailable authoritative read should return a temporary error rather than silently presenting stale funds as current.

# 7. How we will validate this decision

I've added the following scenarios to our test specifications:

| Test | Expected behavior |
|---|---|
| Cached $100, actual $80, user bets $100 | Rejected |
| Void committed while cache publisher is stopped | Explicit wallet refresh returns $100 |
| Notification arrives before cache update | Retrieve newer balance from writer |
| Older settlement event arrives late | Cannot overwrite newer cached version |
| Provisional winning payout | Visible but unavailable for spending |
| Confirmed winning payout | Available immediately on explicit refresh |
| Cache outage | Bounded fallback without overwhelming PostgreSQL |

Updated [ADR 06](./docs/decisions/06-balance-reads.md), [data and events](./docs/data-and-events.md) and [validation specifications](./specs/implementation.md).

## Key Learnings:

1. Versioning prevents balance regression, but cannot detect a database change that hasn't reached the cache yet.
2. Real-time notifications improve responsiveness but cannot guarantee immediate consistency by themselves.
3. We can provide different consistency guarantees depending on the user's intention without compromising financial correctness.

---

**My recommendation is to combine Options B and C.**

Use event-driven cache updates and notifications for normal application activity, but always retrieve the authoritative balance when the user explicitly opens or refreshes their wallet.

Would you agree with this approach? It addresses your scenario while preserving most of the performance benefits of caching.

> I agree with that approach, not sure what would be better in terms of performance matter -> sse or websockets, so when we got results the balance is updated. Just to make it clear I don't see any problem of delay with the bet results, what I mean is I willing to take short delays if bets win so the increase of balance take a lit of time and user don't see the refreshness inmediatily, we are aware of that even we have a window to confirm the result. That does not mean that the update wallet should take long but it's ok a window of time.

<details><summary>1 previous message</summary>

> I’ll record that a short display delay is acceptable after settlement, separate from the confirmation window. I’ll also compare SSE and WebSockets for the actual workload: occasional wallet updates across many connected sessions, rather than a continuous stream of odds.
</details>

That clarification is important because it allows us to optimize for **financial correctness and bounded eventual consistency**, rather than unnecessarily pursuing real-time consistency for every balance display.

We should distinguish two independent timing requirements:

| Window | Purpose |
|---|---|
| Winning confirmation window | Business protection against result corrections. |
| Balance propagation window | Technical delay between a committed financial operation and its visibility to the user. |

The first is configurable according to business policy. The second should remain short and measurable.

# SSE vs. WebSockets

Both technologies maintain persistent connections and allow the server to push information to connected clients. The main difference is communication direction.

## Option A — Server-Sent Events (SSE)

SSE establishes a persistent HTTP connection through which the server sends events to the client.

```mermaid
sequenceDiagram
    participant C as Client
    participant S as Notification Service

    C->>S: GET /events
    S-->>C: Connection established

    Note over C,S: Persistent HTTP connection

    S-->>C: Balance updated
    S-->>C: Bet settled
    S-->>C: Winnings confirmed
```

Communication is unidirectional. The client continues using regular HTTP requests for placing bets, withdrawals and other operations.

**Advantages**

- Simple implementation.
- Built-in browser reconnection support.
- Works over HTTP.
- Well suited for occasional server-initiated updates.
- Supports event identifiers for reconnection and recovery.

**Disadvantages**

- Unidirectional communication.
- Text-based messages.
- Requires handling long-lived connections and intermediary timeouts.
- Browser connection limitations when not using HTTP/2.

[MDN — Server-Sent Events](https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events/Using_server-sent_events)

## Option B — WebSockets

WebSockets establish a persistent bidirectional communication channel.

```mermaid
sequenceDiagram
    participant C as Client
    participant S as WebSocket Service

    C->>S: Establish connection
    S-->>C: Connected

    C->>S: Subscribe to wallet updates
    S-->>C: Balance updated
    C->>S: Acknowledgement
    S-->>C: Bet settled
    S-->>C: Market updated
```

Both sides can send messages independently.

**Advantages**

- Bidirectional communication.
- Supports binary and text messages.
- Suitable for high-frequency interactive applications.
- Can serve multiple real-time features through a single connection.

**Disadvantages**

- More connection lifecycle management.
- Requires application-level reconnection and recovery logic.
- Additional complexity around subscriptions, authentication and message routing.
- Potentially unnecessary flexibility for wallet notifications alone.

[RFC 6455 — The WebSocket Protocol](https://www.rfc-editor.org/rfc/rfc6455.html)

## Performance comparison

| Characteristic | SSE | WebSockets |
|---|---|---|
| Communication | Server → Client | Bidirectional |
| Persistent connection | Yes | Yes |
| Delivery latency | Low | Low |
| Message overhead | Text framing | Compact framing |
| Browser reconnection | Built-in | Application-managed |
| Binary messages | No native support | Yes |
| Implementation complexity | Lower | Higher |
| High-frequency odds streaming | Possible | Strong fit |
| Occasional balance updates | Excellent fit | Excellent fit |

WebSockets can be more efficient for high-frequency messaging, but that doesn't mean they will necessarily perform better for our workload.

The performance difference needs to be measured against actual connection counts, message frequency, payload sizes and infrastructure.

# What about our 400,000 concurrent users?

This is where I would challenge introducing a dedicated real-time channel for wallet updates.

If every active user maintained one connection, we would potentially have 400,000 persistent connections.

Even a small periodic heartbeat, assuming one every 30 seconds, would represent approximately:

```text
400,000 / 30 = 13,333 heartbeats per second
```

That is additional traffic before delivering actual business events.

There is also connection memory consumption, reconnection storms, load balancing and infrastructure provisioning to consider.

## My recommendation

I would establish the following priority:

1. **Reuse an existing authenticated WebSocket connection**, if Draftea already maintains one for live sports or odds updates.
2. **Use SSE over HTTP/2** if we need to introduce a new browser channel exclusively for server-initiated notifications.
3. Avoid introducing a dedicated WebSocket infrastructure solely for occasional wallet updates.

There is another important consideration from the brief: **the notification system and frontend are outside our scope**.

Our responsibility is to provide reliable events to the team responsible for delivering those notifications.

We should recommend a transport without coupling our financial architecture to it.

# Proposed architecture

```mermaid
flowchart TD
    S[Settlement Worker] --> DB[(PostgreSQL)]
    DB --> O[Transactional Outbox]
    O --> P[Event Publisher]

    P --> C[Balance Cache Consumer]
    P --> N[Notification Service]

    C --> R[(Versioned Cache)]

    N -->|SSE or existing WebSocket| U[Connected Clients]

    U -->|Balance request| API[Wallet API]
    API --> R
    API -->|Explicit refresh or stale version| DB
```

The notification should contain minimal information:

```json
{
  "type": "BALANCE_UPDATED",
  "version": 43
}
```

We don't need to expose monetary amounts through the notification channel. The authenticated client can retrieve the updated balance through the Wallet API.

## An additional performance optimization

Imagine a user has five winning bets settled within one second.

Instead of sending five notifications and triggering five balance requests:

```text
Version 41
Version 42
Version 43
Version 44
Version 45
```

The notification system could consolidate them into a single refresh notification:

```json
{
  "type": "BALANCE_UPDATED",
  "version": 45
}
```

This is called **event coalescing**.

We preserve every financial event and ledger entry. We consolidate only the notification that tells the client to refresh.

This is especially useful during simultaneous market settlements.

# Proposed freshness SLO

Given your tolerance for short delays, I would propose these initial engineering targets:

| Operation | Proposed target |
|---|---|
| Successful placement response | Include committed balance |
| Explicit wallet refresh | Current committed database state |
| Background balance propagation | p95 ≤ 2 seconds |
| Background balance propagation | p99 ≤ 5 seconds |
| Missed notification | Recover through snapshot refresh |
| Financial authorization | Always authoritative database state |

These are proposed targets, not benchmark results. The propagation clock starts when the corresponding financial change commits, not when the match finishes.

---

## ✅ Decision 06 — Accepted

| Component | Decision |
|---|---|
| Background balance display | Versioned cache |
| Explicit wallet refresh | PostgreSQL writer |
| Financial authorization | PostgreSQL writer |
| Cache synchronization | Transactional Outbox and events |
| Consistency | Bounded eventual consistency for background displays |
| Notification transport | Reuse existing authenticated channel or recommend SSE |
| Notification optimization | Coalesce refresh hints |

I've updated [ADR 06](./docs/decisions/06-balance-reads.md), [assumptions](./docs/assumptions.md), [data and events](./docs/data-and-events.md), [operations](./docs/operations.md) and [validation specifications](./specs/implementation.md).

## Key Learnings:

1. Financial consistency does not require instantaneous UI consistency.
2. SSE is sufficient for one-way wallet notifications; existing WebSockets should be reused when appropriate.
3. Notifications can be consolidated, but financial events must never be discarded.
4. Notification delivery must never block financial settlement.

**Next is Decision 07 — Event distribution and schema evolution.** This is where we need to decide how notifications, bonuses, risk, analytics and regulatory reporting receive our events, including delivery guarantees, ordering, replay capabilities and schema compatibility.

We'll also evaluate whether our existing SQS strategy is sufficient or whether we need SNS, EventBridge, Kafka or another messaging architecture.

> So we are assuming there are a mechanism that handle that notification, it make sense as we receive updates from odds and markets.

Exactly. We assume Draftea already has a notification infrastructure supporting live odds and market updates.

Our responsibility is to publish reliable wallet events, not to build another real-time communication system.

One important distinction: **market updates can be public, but wallet notifications must be private and restricted to authenticated sessions belonging to the wallet owner.** We need to confirm that the existing infrastructure supports this.

I've documented this in [Assumptions](./docs/assumptions.md) and [ADR 06](./docs/decisions/06-balance-reads.md).

## Key Learnings:

1. Reuse existing notification infrastructure rather than introducing additional connections.
2. Notification delivery must remain independent of financial correctness.

**Decision 06 is closed.** Next: Decision 07 — Event distribution, delivery guarantees, ordering and schema evolution.

> We should add that in assumptions. Lets move to next gate

<details><summary>1 previous message</summary>

> The wallet-alert assumption is already in the brief’s deliverables. I’ll make the distinction from public odds feeds explicit, then compare event delivery options for the five downstream teams, including what happens when one team falls behind or needs a replay.
</details>

Added to [assumptions.md](./docs/assumptions.md), explicitly distinguishing private wallet notifications from public market updates.

# Decision 07 — Event distribution and schema evolution

The challenge requires us to define what other teams receive, with what delivery guarantees, ordering and schema evolution.

We have five downstream consumers:

| Consumer | Interest |
|---|---|
| Notifications | Balance updates, settlement results |
| Bonuses | Qualifying bets and outcomes |
| Risk | Financial movements and betting activity |
| Analytics | Betting behavior and market performance |
| Regulatory reporting | Financial records, settlements and corrections |

We don't design their internal systems. We define the contracts they can rely on.

## 1. Why not reuse our existing SQS queue?

Our settlement architecture uses SQS to distribute work among competing workers.

```mermaid
flowchart LR
    Q[Settlement SQS] --> W1[Worker 1]
    Q --> W2[Worker 2]
    Q --> W3[Worker 3]
```

A settlement job should be processed once logically by one worker.

However, when a bet is accepted, multiple independent teams need their own copy of that event.

This is a different messaging pattern called **Publish/Subscribe (Pub/Sub)**.

# Option A — Amazon SNS + SQS

This would be my initial recommendation.

We introduce Amazon SNS to distribute events, with independent SQS queues for each consumer.

```mermaid
flowchart TD
    DB[(PostgreSQL)] --> O[Transactional Outbox]
    O --> P[Event Publisher]
    P --> SNS[SNS Topics]

    SNS --> Q1[SQS Notifications]
    SNS --> Q2[SQS Bonuses]
    SNS --> Q3[SQS Risk]
    SNS --> Q4[SQS Analytics]
    SNS --> Q5[SQS Regulatory]

    Q1 --> N[Notifications]
    Q2 --> B[Bonuses]
    Q3 --> R[Risk]
    Q4 --> A[Analytics]
    Q5 --> C[Reporting]
```

SNS distributes events to subscribed queues, which retain them for independent processing. [AWS SNS/SQS fan-out documentation](https://docs.aws.amazon.com/sns/latest/dg/sns-sqs-as-subscriber.html)

### Example scenario

A user places a bet. We generate:

```json
{
  "event_id": "evt-789",
  "type": "BetAccepted",
  "schema_version": 1,
  "stream_id": "bet-123",
  "seq": 1,
  "occurred_at": "2026-12-14T15:00:00Z",
  "data": {
    "bet_id": "bet-123",
    "market_id": "market-100",
    "selection_id": "mexico-wins",
    "stake_minor": 10000,
    "currency": "MXN",
    "odds": "2.00"
  }
}
```

SNS distributes the event to the relevant authorized subscribers.

If Analytics is unavailable for 30 minutes, its queue accumulates messages while Risk and Bonuses continue operating normally.

### Advantages

- Independent consumer scaling and recovery.
- Reuses our existing SQS operational knowledge.
- Managed infrastructure.
- Straightforward integration with AWS.
- Consumer failures don't directly block financial transactions.

### Disadvantages

- Duplicate and out-of-order delivery are possible.
- Additional cost for every message distributed.
- Historical replay requires a separate mechanism.
- Publishing quotas must be validated against peak traffic.

# Option B — Amazon EventBridge

EventBridge introduces an event bus with configurable routing rules.

```mermaid
flowchart TD
    P[Event Publisher] --> EB[EventBridge]

    EB -->|BetAccepted| R[Risk Queue]
    EB -->|BetOutcomeRecorded| B[Bonuses Queue]
    EB -->|WalletRefreshRequested| N[Notifications Queue]
    EB -->|Financial events| C[Reporting Queue]
    EB --> AR[Event Archive]
```

### Advantages

- Flexible content-based routing.
- Managed event archiving and replay.
- Useful when integrating many independent domains.
- Less custom routing logic.

### Disadvantages

- Additional routing rules and service quotas.
- No strict event ordering guarantee.
- Replay does not necessarily preserve original order.
- Additional cost considerations at high throughput.

[AWS EventBridge archive and replay documentation](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-archive.html)

# Option C — Apache Kafka / Amazon MSK

Kafka approaches the problem differently. Instead of distributing independent message copies through queues, it maintains a retained event log.

```mermaid
flowchart TD
    P[Event Publisher] --> K[Kafka Cluster]

    K --> T1[Bet Events]
    K --> T2[Wallet Events]
    K --> T3[Settlement Events]

    T1 --> A[Analytics Consumer Group]
    T1 --> B[Bonuses Consumer Group]
    T2 --> R[Risk Consumer Group]
    T2 --> C[Regulatory Consumer Group]
    T3 --> N[Notifications Consumer Group]
```

Every consumer group maintains its own reading position, called an offset.

Imagine the following event history:

```text
Offset 100 → BetAccepted
Offset 101 → BetOutcomeRecorded
Offset 102 → WinningsReleased
Offset 103 → BetOutcomeCorrected
```

Different consumers can independently process and replay these events within the configured retention period.

### Advantages

- Designed for high-throughput event streaming.
- Native historical replay.
- Independent consumer offsets.
- Ordering within partitions.
- Suitable for analytics and event-driven architectures.

### Disadvantages

- More operational knowledge required.
- Partition and capacity planning.
- Consumer lag and rebalancing management.
- Potentially excessive complexity for six backend engineers.

[Apache Kafka architecture documentation](https://kafka.apache.org/41/getting-started/introduction/)

# 2. Architecture comparison

| Criteria | SNS + SQS | EventBridge | Kafka/MSK |
|---|---|---|---|
| Operational complexity | Low | Low–medium | Higher |
| Independent consumers | Yes | Yes | Yes |
| Historical replay | Separate mechanism | Managed archive | Native |
| Ordering | Not guaranteed with Standard | Not guaranteed | Per partition |
| Routing flexibility | Good | Excellent | Topic-based |
| High throughput | Quota-dependent | Quota-dependent | Partition-dependent |
| Existing stack compatibility | Excellent | Excellent | Requires new technology |
| Fit for six engineers | Excellent | Good | Depends on existing infrastructure |

## 3. An important capacity consideration

We should not underestimate the volume of events our system generates.

Using our previous capacity assumptions:

| Event source | Events/s |
|---|---:|
| Bet accepted | 12,000 |
| Wallet posting from placement | 12,000 |
| Settlement outcomes | 15,000 |
| **Subtotal** | **39,000** |

This doesn't include additional settlement postings, winnings releases, notifications, deposits, withdrawals or retries.

With our proposed subscriptions, this subset alone could generate **132,000 downstream message deliveries per second**.

There is an important finding here: AWS documents an SNS publishing quota of 30,000 messages/s in `us-east-1`, including messages sent through batch requests. This is an adjustable quota, and other regions have different limits.

[AWS SNS quotas](https://docs.aws.amazon.com/general/latest/gr/sns.html)

Consequently, SNS is viable only if we validate regional quotas, capacity increases, backlog recovery and cost. We should not assume it will handle our workload automatically.

# 4. What guarantees should we offer?

Regardless of which infrastructure we choose, I recommend the following contracts.

| Guarantee | Strategy |
|---|---|
| Delivery | At least once |
| Duplicate handling | Stable event ID and idempotent consumers |
| Financial correctness | Transactional outbox |
| Ordering | Per-wallet and per-bet logical sequence |
| Global ordering | Not guaranteed |
| Consumer isolation | Independent queues or consumer groups |
| Failed messages | Dead-letter handling and controlled replay |
| Audit | Immutable financial records retained for five years |
| Schema evolution | Versioned, backward-compatible contracts |

### Why not guarantee exactly-once delivery?

Consider this scenario:

1. Our publisher sends an event.
2. The broker receives it successfully.
3. The acknowledgement is lost.
4. Our publisher retries.

The consumer could receive the same event twice.

Instead of relying on exactly-once transport, we require consumers to produce **idempotent business effects**.

For example, Bonuses must not grant the same bonus twice because it received `BetAccepted` twice.

# 5. Event catalog

I propose starting with these domain events:

| Event | Trigger |
|---|---|
| `BetAccepted` | Bet successfully committed |
| `BetOutcomeRecorded` | Initial result or corrected outcome recorded |
| `WinningsReleased` | Confirmed winnings become spendable |
| `WalletPostingRecorded` | Financial movement committed |
| `WalletRefreshRequested` | Visible wallet state changes |

Importantly, these events would not all be published to the same unrestricted topic.

### Security boundaries

| Topic | Authorized consumers |
|---|---|
| Betting lifecycle | Bonuses, Risk, Analytics, Reporting |
| Financial postings | Risk, Reporting |
| Private refresh hints | Notifications |
| Internal wallet snapshots | Authorized cache infrastructure only |

We should enforce access through topic and queue policies, not merely message filters.

No bank details, authentication credentials or personal identification documents should be included in general integration events.

# 6. Schema evolution

Imagine our original event contains:

```json
{
  "schema_version": 1,
  "stake_minor": 10000,
  "currency": "MXN"
}
```

We introduce an optional field:

```json
{
  "schema_version": 1,
  "stake_minor": 10000,
  "currency": "MXN",
  "country": "MX"
}
```

This is backward-compatible if existing consumers tolerate unknown fields.

However, changing the representation of `stake_minor` or removing `currency` would constitute a breaking change.

For breaking changes:

1. Introduce schema version 2.
2. Publish both versions during a controlled migration.
3. Preserve the logical event ID to prevent duplicate effects.
4. Validate consumer compatibility.
5. Retire version 1 after consumer sign-off.

---

# My recommendation

Given our team size and current architecture:

| Component | Recommendation |
|---|---|
| Event distribution | SNS Standard |
| Consumer isolation | SQS Standard per team |
| Reliable publishing | Transactional Outbox |
| Serialization | Versioned JSON with schema validation |
| Ordering | Logical aggregate sequences |
| Historical recovery | Targeted replay from retained events |
| Future alternative | Kafka if throughput, replay or ordering requirements justify it |

However, **if Draftea already operates Kafka as shared infrastructure, I would seriously reconsider choosing SNS.** That would remove a significant portion of Kafka's operational disadvantage.

I've drafted:

- [ADR 07 — Event distribution](./docs/decisions/07-event-delivery.md)
- [Event catalog and delivery guarantees](./docs/data-and-events.md)
- [Event capacity calculations](./docs/operations.md)
- [Validation specifications](./specs/implementation.md)

All remain proposals. The documents are within their respective page limits.

## Key Learnings:

1. Settlement commands and downstream domain events require different messaging patterns.
2. Event distribution can generate significantly more traffic than the original business transactions.
3. Message retention and financial audit retention are separate requirements.
4. Consumer isolation must include both operational and security boundaries.

---

**Before deciding, I'd like to explore two questions with you:**

- Do you prefer **SNS + SQS for operational simplicity**, or **Kafka for high-throughput streaming and native replay**?
- Should downstream teams be able to independently replay historical events, or is a controlled replay mechanism managed by our team sufficient?

The second question could substantially influence the first decision.

> let's breake advantage and disadvanage between sns+ sqs vs Kafka. In simple terms

Let's forget about technical terminology for a moment and understand the fundamental difference.

# 1. SNS + SQS — A postal service

Imagine our system is a company that sends letters to different departments.

- **SNS** is the postal service responsible for distributing copies.
- **SQS** is each department's mailbox.

When someone places a bet, we send an event.

```mermaid
flowchart LR
    A[Bet Accepted] --> SNS[SNS]
    SNS --> Q1[Risk mailbox]
    SNS --> Q2[Analytics mailbox]
    SNS --> Q3[Bonuses mailbox]
    SNS --> Q4[Reporting mailbox]
```

Each department:

1. Receives its own copy.
2. Processes it independently.
3. Deletes it when finished.

If Analytics is offline, its letters accumulate in its mailbox while everyone else continues working.

**But once a department processes and deletes a letter, it cannot retrieve it from that mailbox again.**

We would need a separate archive to recover it.

# 2. Kafka — A shared history book

Imagine instead that we maintain a book containing everything that happens in our system.

Every department has access to the book and maintains its own bookmark.

```mermaid
flowchart TD
    subgraph K[Kafka Event History]
        E1[001 - Deposit confirmed]
        E2[002 - Bet accepted]
        E3[003 - Bet settled]
        E4[004 - Winnings released]
        E5[005 - Result corrected]
    end

    R[Risk] --> E5
    A[Analytics] --> E2
    B[Bonuses] --> E4
    C[Reporting] --> E3
```

- Risk has processed everything.
- Analytics is three events behind.
- Bonuses is one event behind.
- Reporting is two events behind.

Every department reads at its own pace.

**Reading an event does not delete it.** A department can move its bookmark backward and process previous events again, provided they are still retained.

[Apache Kafka documentation](https://kafka.apache.org/41/getting-started/introduction/)

---

# 3. Let's compare real scenarios

## Scenario A — Analytics goes offline for two hours

### SNS + SQS

Messages accumulate in the Analytics queue. When the service returns, it processes them.

### Kafka

Analytics stops advancing its bookmark. When it returns, it continues reading from its previous position.

**Winner: Tie.** Both handle this scenario well, assuming sufficient retention.

---

## Scenario B — Analytics discovers a bug from three days ago

Imagine the Analytics team realizes that they calculated revenue incorrectly for the last three days.

They deploy a fix and need to process those events again.

### SNS + SQS

The messages were already processed and deleted.

They need to:

- Request historical events from our system.
- Retrieve them from an archive.
- Reprocess them through a controlled mechanism.

### Kafka

They move their bookmark back three days and reprocess the retained events.

Our financial system doesn't need to participate.

**Winner: Kafka.**

---

## Scenario C — A new Fraud Detection team joins

The new team wants to analyze the previous 30 days of betting activity.

### SNS + SQS

We create a new subscription.

They start receiving new events, but historical events require a separate backfill.

### Kafka

We grant access to the appropriate topics, and they can start reading from 30 days ago if our retention policy supports it.

**Winner: Kafka.**

---

## Scenario D — Events arrive in the wrong order

Imagine our system generates these events:

```text
1. Deposit $100
2. Place bet $80
3. Win $160
4. Withdraw $100
```

### SNS Standard + SQS Standard

A consumer could receive them in this order:

```text
1. Place bet $80
2. Deposit $100
3. Withdraw $100
4. Win $160
```

We need application-level sequence numbers and handling for missing or reordered events.

AWS also offers FIFO alternatives, but those introduce additional constraints.

### Kafka

We can use the wallet ID as the partition key.

Events belonging to the same wallet are sent to the same partition and read in the order they were published.

```mermaid
flowchart LR
    W1[Wallet A] --> P1[Partition 1]
    W2[Wallet B] --> P2[Partition 2]
    W3[Wallet C] --> P3[Partition 3]
```

We still need to ensure our publisher produces them in the correct order.

**Winner: Kafka**, compared with Standard SNS/SQS.

---

## Scenario E — Our team has to maintain the infrastructure

Remember that we have six backend engineers.

### SNS + SQS

AWS manages the messaging infrastructure.

Our responsibilities primarily include:

- Queue configuration.
- Permissions.
- Retry policies.
- Dead-letter queues.
- Monitoring.

### Kafka

Even with Amazon MSK (managed Kafka), we need to understand and manage:

- Partitions.
- Consumer groups.
- Retention policies.
- Consumer lag.
- Rebalancing.
- Capacity planning.
- Broker and storage configuration, depending on deployment mode.

**Winner: SNS + SQS.**

---

## Scenario F — A football match ends and millions of events are generated

### SNS + SQS

SNS distributes messages to all relevant queues.

The infrastructure handles bursts, provided we have sufficient publishing quotas. Each additional subscriber increases delivery volume and associated costs.

### Kafka

Events are appended to partitioned logs, and consumer groups read them independently.

Kafka is particularly attractive for sustained, high-volume event streaming with multiple consumers.

However, we still need enough partition, storage and network capacity.

**Winner: Kafka for sustained streaming workloads, subject to sizing and benchmarks.**

---

# 4. Advantages and disadvantages

| Capability | SNS + SQS | Kafka |
|---|---|---|
| Easy to implement | 🟢 Excellent | 🟡 Moderate |
| Easy to maintain | 🟢 Excellent | 🟡 Moderate |
| Independent consumers | 🟢 Yes | 🟢 Yes |
| Historical replay | 🔴 Separate mechanism | 🟢 Native |
| Event ordering | 🟡 Requires additional mechanisms | 🟢 Per partition |
| Adding new consumers | 🟢 Easy | 🟢 Easy |
| Historical data for new consumers | 🔴 Requires backfill | 🟢 Available within retention |
| High sustained throughput | 🟡 Quota-dependent | 🟢 Designed for streaming |
| Automatic workload buffering | 🟢 Yes | 🟢 Yes |
| Operational learning curve | 🟢 Low | 🟡 Higher |
| Long-term event retention | 🔴 SQS maximum 14 days* | 🟢 Configurable |
| Cost at low traffic | 🟢 Generally attractive | 🟡 Deployment-dependent |
| Cost at high traffic | 🟡 Must calculate | 🟡 Must calculate |

*For SQS, this applies to unremoved messages. [AWS SQS quotas](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/quotas-messages.html)

# 5. Which one fits our challenge better?

There is something important to consider: **we don't need to choose one technology for every messaging requirement.**

Our settlement jobs and downstream events solve different problems.

| Requirement | Technology I would favor |
|---|---|
| Distribute settlement jobs | SQS |
| Retry failed settlement jobs | SQS |
| Distribute financial events to multiple teams | Kafka |
| Allow historical event replay | Kafka |
| Maintain event ordering per wallet | Kafka |
| Immutable financial source of truth | PostgreSQL ledger |
| Five-year regulatory audit | Dedicated immutable storage |

This gives us another architectural possibility:

```mermaid
flowchart TD
    PG[(PostgreSQL)]
    PG --> O[Transactional Outbox]

    O --> P[Publisher]

    P --> SQS[SQS]
    P --> K[Kafka]

    SQS --> SW[Settlement Workers]

    K --> R[Risk]
    K --> A[Analytics]
    K --> B[Bonuses]
    K --> N[Notifications]
    K --> C[Regulatory Reporting]
```

That's a technically attractive architecture, but we introduce two different messaging technologies that our team must operate.

# 6. My recommendation

I would base our decision on whether Draftea already has an established event-streaming platform.

### If Draftea already uses Kafka

I would choose **Kafka for downstream events and SQS for settlement jobs**.

We benefit from existing infrastructure, operational knowledge, replay and partition ordering.

### If we are building everything from scratch

I would initially favor **SNS + SQS**, provided we validate throughput quotas and costs, with a dedicated historical event recovery mechanism.

The simplicity is valuable for a six-engineer team.

## Key Learnings:

1. SQS is primarily a work queue. Kafka is primarily a retained event log.
2. Both technologies handle unavailable consumers. Kafka's major advantage is replaying events that have already been processed.
3. Neither technology replaces our immutable financial ledger.
4. Kafka and SQS are not mutually exclusive.

---

**Personally, I think historical replay is particularly valuable for this challenge** because we have financial transactions, result corrections, analytics, risk and regulatory reporting.

Would you prefer that we explore **Kafka for downstream events while maintaining SQS for settlement**, including the additional infrastructure cost and operational complexity this would introduce?

> why sqs for settlement workers and why not kafka for the others?

Exactly. **SQS for settlement workers and Kafka for downstream consumers** is a combination I would seriously consider.

The reason for using both is that we're solving two fundamentally different problems.

# 1. SQS for settlement — Commands

A command represents **something that needs to happen**.

For example:

```json
{
  "command": "ProcessSettlementJob",
  "job_id": "job-123",
  "run_id": "run-456"
}
```

We want one worker to complete this job. We don't need five different services processing the same settlement.

```mermaid
flowchart TD
    Q[SQS]

    Q -->|Job 1| W1[Worker 1]
    Q -->|Job 2| W2[Worker 2]
    Q -->|Job 3| W3[Worker 3]

    W1 --> DB[(PostgreSQL)]
    W2 --> DB
    W3 --> DB
```

SQS fits naturally because:

- Workers compete for available jobs.
- Failed jobs can be delivered again.
- We can add workers without redesigning the queue.
- Persistent failures can be isolated in a DLQ.
- We don't need historical replay of completed commands.

PostgreSQL prevents duplicate financial effects, even if SQS delivers the same message multiple times.

[AWS SQS delivery semantics](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/standard-queues.html)

# 2. Kafka for downstream consumers — Events

An event represents **something that already happened**.

For example:

```json
{
  "event": "BetSettled",
  "bet_id": "bet-123",
  "outcome": "WON",
  "payout_minor": 20000,
  "currency": "MXN"
}
```

Multiple independent teams are interested in this information.

```mermaid
flowchart TD
    P[Event Publisher] --> K[Kafka]

    K --> N[Notifications]
    K --> R[Risk]
    K --> B[Bonuses]
    K --> A[Analytics]
    K --> C[Regulatory Reporting]
```

Kafka fits naturally because:

- Multiple consumer groups can independently consume the same event.
- Each consumer controls its reading position.
- Historical events can be replayed within retention.
- Events can be partitioned by wallet or bet ID.
- New consumers can access historical information without requesting a backfill from our application.

[Apache Kafka documentation](https://kafka.apache.org/41/getting-started/introduction/)

# 3. Why not use Kafka for everything?

We absolutely could.

Kafka also supports distributing work among consumers belonging to the same consumer group.

However, with traditional Kafka consumer groups, parallelism is tied to partitions.

Imagine we configure 10 partitions:

| Workers | Active consumers | Idle consumers |
|---:|---:|---:|
| 5 | 5 | 0 |
| 10 | 10 | 0 |
| 20 | 10 | 10 |
| 50 | 10 | 40 |

Adding more consumers doesn't automatically increase processing parallelism beyond the partition count.

With SQS Standard, workers can dynamically retrieve independent jobs without this partition assignment constraint.

Another difference is failure recovery:

| Scenario | SQS | Traditional Kafka consumer groups |
|---|---|---|
| Worker crashes | Visibility timeout and redelivery | Consumer reassignment and offset recovery |
| Individual job fails | Retry that message | Requires an offset and retry strategy |
| Persistent failure | Managed DLQ | Typically implemented through additional topics and logic |
| Increase parallelism | Add workers within capacity limits | Consider partition count |
| Historical replay | Not native after deletion | Native within retention |

Kafka can solve these problems, but SQS provides a simpler model for our specific settlement workload.

# 4. Why not use SNS + SQS for everything?

We could also do that.

Our main disadvantage would be losing native historical replay for downstream teams.

Imagine the Risk team discovers a bug and wants to reprocess the last seven days of financial activity.

- **SNS + SQS:** We need a separate archive and replay mechanism.
- **Kafka:** The Risk team can reposition its consumer offsets and reprocess retained events.

For a financial platform with multiple downstream consumers, I find that capability valuable.

# 5. Proposed combined architecture

```mermaid
flowchart TD
    subgraph Application[Go Modular Monolith]
        API[API]
        SW[Settlement Workers]
        EP[Event Publisher]
    end

    API --> DB[(PostgreSQL)]
    SW --> DB

    DB --> OB[Transactional Outbox]
    OB --> EP

    EP -->|Commands| SQS[Amazon SQS]
    SQS --> SW
    SQS --> DLQ[Dead Letter Queue]

    EP -->|Domain Events| K[Amazon MSK / Kafka]

    K --> N[Notifications]
    K --> R[Risk]
    K --> B[Bonuses]
    K --> A[Analytics]
    K --> C[Regulatory Reporting]
```

Both messaging mechanisms reuse our transactional outbox and publisher infrastructure.

## Responsibilities

| Technology | Responsibility |
|---|---|
| PostgreSQL | Financial correctness, ledger and progress |
| Redis/Valkey | Versioned balance caching |
| SQS | Internal settlement work distribution |
| Kafka/MSK | Downstream domain event distribution and replay |

# 6. What are we giving up?

The main disadvantage of this architecture is **operational complexity**.

We would maintain:

- Two messaging integrations.
- Two different failure recovery mechanisms.
- Additional monitoring and alerting.
- Kafka partition and retention management.
- Additional infrastructure costs.

However, these responsibilities could be justified because each technology has a well-defined purpose.

We should also remember that adopting Kafka does not mean we need to build our own Kafka cluster. We can evaluate managed Amazon MSK options during our infrastructure and cost analysis.

## Key Learnings:

1. **SQS distributes work. Kafka distributes knowledge about completed work.**
2. Replaying financial events must never accidentally re-execute financial commands.
3. Using two messaging technologies can be justified when they solve genuinely different problems.
4. PostgreSQL remains the financial authority regardless of messaging technology.

**I would be comfortable adopting this hybrid messaging architecture**, provided we explicitly document the operational and financial tradeoffs for our six-engineer team.

Would you like to commit to **SQS for internal commands and Kafka for downstream domain events** as our Decision 07?

> yes, it is clear, let's move to the next gate

<details><summary>1 previous message</summary>

> I’ll record SQS for settlement commands and Kafka for downstream events, then update the capacity and replay assumptions. For Gate 08, I’ll use a stolen login session as the test case: what would still prevent someone from withdrawing money?
</details>

## ✅ Decision 07 — Accepted

| Responsibility | Technology |
|---|---|
| Internal settlement commands | Amazon SQS |
| Downstream domain events | Apache Kafka |
| Reliable publication | Transactional Outbox |
| Delivery guarantee | At least once |
| Ordering | Per wallet or bet, using partition keys and logical sequences |
| Historical replay | Kafka retention and independent consumer groups |
| Financial audit | Immutable financial records, independent of Kafka |

Updated [ADR 07](./docs/decisions/07-event-delivery.md), [architecture](./docs/architecture.md), [data and events](./docs/data-and-events.md), [operations](./docs/operations.md) and [specifications](./specs/implementation.md).

---

# Decision 08 — Security and financial protection

This is our last architectural decision gate, and one of the most important given your original requirements.

I would organize security into five areas:

| Area | What we protect against |
|---|---|
| 08A — User authentication and authorization | Phishing, account takeover, stolen sessions |
| 08B — Withdrawal security | Unauthorized financial transactions |
| 08C — External integrations | Forged payment confirmations and fraudulent results |
| 08D — Infrastructure and data protection | Unauthorized access, data exposure, compromised services |
| 08E — Operational security | Insider threats, compromised employees and incident recovery |

These will be consolidated into one ADR and our architecture and operations documents, respecting the eight-ADR limit.

We'll follow the [AWS Well-Architected Security Pillar](https://docs.aws.amazon.com/wellarchitected/latest/security-pillar/security.html), particularly least privilege, separation of duties, traceability and defense in depth.

# 08A and 08B — Authentication and withdrawal security

Let's start with a scenario.

A user has **$50,000 MXN** in their wallet. Someone obtains access to their authenticated session.

From our backend's perspective, the session is valid.

The attacker requests a withdrawal of $45,000.

Our database validates that sufficient funds exist.

**What prevents the money from leaving the platform?**

All our previous architectural decisions guarantee financial consistency, but none of them guarantees that the legitimate customer authorized this operation.

We need an additional security boundary.

## Option A — Require fresh authorization for every withdrawal

Regardless of the withdrawal amount, the user must explicitly authorize the transaction.

```mermaid
sequenceDiagram
    participant U as User
    participant API as Wallet API
    participant ID as Identity Provider
    participant DB as PostgreSQL

    U->>API: Request withdrawal
    API->>API: Validate session and ownership
    API->>ID: Request transaction authorization
    ID->>U: Confirm using passkey
    U->>ID: Approve
    ID-->>API: Verified authorization
    API->>DB: Reserve funds and register withdrawal
```

I would favor **passkeys using WebAuthn** over SMS verification codes because WebAuthn provides phishing-resistant authentication through domain binding.

[NIST Digital Identity Guidelines](https://pages.nist.gov/800-63-4/sp800-63b.html)

**Advantages**

- A stolen session alone is insufficient.
- Consistent authorization policy.
- Straightforward auditing.

**Disadvantages**

- Additional friction for every withdrawal.
- Dependency on the identity provider.
- Requires secure enrollment and account recovery.

## Option B — Risk-based authorization

We evaluate the risk of each withdrawal.

| Scenario | Action |
|---|---|
| Familiar device and verified destination | Allow under policy |
| New device | Require additional authentication |
| Recently changed destination | Require additional verification |
| Unusual withdrawal amount | Require additional authentication |
| Suspicious activity | Temporarily hold and review |

**Advantages**

- Better experience for frequent legitimate customers.
- Less authentication friction.
- Adaptable to different risk profiles.

**Disadvantages**

- More complex implementation.
- Incorrect risk classifications can expose customer funds.
- Requires reliable risk signals and monitoring.
- Depends on systems outside our scope.

## Option C — Mandatory authorization plus risk-based restrictions

This is my recommendation.

Every withdrawal requires fresh authorization. Higher-risk operations require additional controls.

```mermaid
flowchart TD
    A[Withdrawal request] --> B[Validate identity and ownership]
    B --> C[Validate verified destination]
    C --> D[Fresh transaction authorization]
    D --> E{Risk assessment}

    E -->|Normal| F[Reserve funds]
    E -->|Elevated| G[Hold for additional review]
    E -->|Unacceptable| H[Reject and alert]

    F --> I[Register payout request]
    G --> J[Risk review]
    J -->|Approved| F
    J -->|Rejected| H
```

For example, an account that recently completed an identity recovery process should not automatically regain unrestricted withdrawal privileges.

## Comparison

| Criteria | A. Mandatory authorization | B. Risk-based | C. Combined |
|---|---|---|---|
| Stolen-session protection | High | Variable | High |
| User friction | Medium | Low | Medium–high |
| Suspicious transaction handling | Limited | Good | Strong |
| Implementation complexity | Medium | Higher | Higher |
| Operational review | Limited | Required | Required |
| Residual fraud risk | Medium | Variable | Lower, not eliminated |

---

# An important distinction: Authentication vs. transaction authorization

Authenticating the user again is not enough by itself.

Imagine the legitimate user authorizes a withdrawal of $500, but the requested amount or destination subsequently changes.

We must bind the approval to the **specific financial operation**.

For example:

```json
{
  "authorization_id": "auth-123",
  "withdrawal_id": "wd-789",
  "wallet_id": "wallet-456",
  "amount_minor": 50000,
  "currency": "MXN",
  "destination_id": "verified-account-001",
  "destination_version": 3,
  "status": "PENDING"
}
```

The server stores these details and associates them with a short-lived, single-use authorization challenge.

Before execution, we verify that:

- The authenticated customer owns the wallet.
- The amount and currency remain unchanged.
- The verified destination remains unchanged.
- Authorization has not expired.
- Authorization has not already been consumed.
- No account restriction prevents execution.

If any relevant detail changes, the authorization becomes invalid.

The authorization consumption, funds reservation and withdrawal registration must happen in the same database transaction.

This follows [OWASP's transaction authorization recommendations](https://cheatsheetseries.owasp.org/cheatsheets/Transaction_Authorization_Cheat_Sheet.html).

A passkey protects authentication, but it does not by itself guarantee that a customer understood the transaction or that their device is uncompromised.

# What about betting?

I would not require additional authentication for every bet. That would negatively affect both the user experience and our placement latency target.

Instead:

| Operation | Proposed security requirement |
|---|---|
| Read balance | Authenticated session and ownership |
| Place bet | Authenticated session, ownership and applicable restrictions |
| Withdraw money | Fresh transaction-specific authorization |
| Change withdrawal destination | Fresh authorization and independent verification |
| Recover account | Restricted financial capabilities until verification |
| Manual financial adjustment | Privileged access, dual approval and immutable audit |

Registration, KYC and identity management remain outside our implementation scope. We define the guarantees we require from those systems.

# How we will validate this decision

| Test | Expected outcome |
|---|---|
| Stolen session without fresh authorization | Withdrawal rejected |
| Amount changes after approval | Authorization invalidated |
| Destination changes after approval | Authorization invalidated |
| Same authorization submitted twice | Only one withdrawal |
| Two simultaneous withdrawal requests | No overspending |
| Expired authorization | Rejected |
| Account restricted before payout dispatch | Dispatch blocked |
| Payment provider times out | Funds remain reserved pending reconciliation |

I've drafted [ADR 08 — Withdrawal security](./docs/decisions/08-withdrawal-security.md) and the [security validation specifications](./specs/implementation.md). This remains a proposal.

## Key Learnings:

1. Financial consistency and financial authorization solve different problems.
2. A valid authenticated session should not automatically grant unrestricted access to money.
3. Transaction approval must be bound to the exact amount and destination.
4. Security must remain effective during account recovery, not only during normal authentication.

---

**My recommendation is Option C: mandatory fresh authorization for every withdrawal, combined with additional risk-based controls.**

Before moving into infrastructure security and external provider protection, I'd like your opinion on two business rules:

- Should we allow withdrawals **only to previously verified payment destinations belonging to the customer**?
- Should we introduce a **configurable withdrawal restriction window** after sensitive changes such as account recovery or adding a new payment destination?

I would recommend both, subject to confirmation from Risk and Product.

> Taking in consideration that we will have mobile and desktop (web client) apps. Operation regarding money should be allowed in trusted devices. Regarding web, I like the idea of reauthenticate the user, its important to enhance security over performance or user experience. It's a trade off I choose to pick. We can add an external mechanisim to face match with liveness assuming that users went trough kyc onboarding flow. This must be recorded in the according deliverable

<details><summary>1 previous message</summary>

> I’ll record trusted devices and fresh web authentication as requirements. I’ll also make clear when the external KYC check applies, since a live face match and proof that a device is trusted answer different questions.
</details>

Agreed. **Security takes priority over performance and user convenience when moving money.** I've recorded this explicitly as an architectural decision.

### Gate 08 — Customer security

| Operation | Mobile | Desktop web |
|---|---|---|
| Check balance | Authenticated session | Authenticated session |
| Place bet | Trusted device | Trusted device + fresh authentication |
| Withdraw money | Trusted device + fresh authentication* | Trusted device + fresh authentication |
| Register new device | Identity verification* | Identity verification* |
| Settlement and refunds | Independent of customer authentication | Independent of customer authentication |

\* Proposed additional controls, pending your approval.

### External facial verification

We assume customers have completed KYC onboarding. An external provider can perform:

- **Face matching:** Is this the same person who completed KYC?
- **Liveness detection:** Is a real person present during verification?

Our wallet receives only a signed verification decision. We never store facial images, videos or biometric templates.

This follows [NIST's biometric verification guidance](https://pages.nist.gov/800-63-4/sp800-63a.html).

### When should we require facial verification?

| | Option A — Every withdrawal | Option B — Sensitive situations |
|---|---|---|
| Security | Additional verification every time | Depends partly on risk classification |
| User friction | High | Moderate |
| External provider cost | Higher | Lower |
| Provider outage | All withdrawals blocked | Affected withdrawals blocked |
| False rejection exposure | Higher | Lower |

**I recommend B**, requiring facial verification for:

- Registering a new trusted device.
- Account recovery.
- Changing withdrawal destinations.
- Suspicious or high-value withdrawals.

Fresh authentication would remain mandatory for every withdrawal, regardless of risk.

### Documentation updated

- [ADR 08 — Security decisions and tradeoffs](./docs/decisions/08-withdrawal-security.md)
- [Assumptions — Trusted devices and existing KYC](./docs/assumptions.md)
- [Architecture](./docs/architecture.md), [Data contracts](./docs/data-and-events.md) and [Operations](./docs/operations.md)
- [Security validation scenarios](./specs/implementation.md)

Both the ADR and assumptions remain within their one-page limits.

## Key Learnings:

1. Authenticating a customer, trusting a device and authorizing a transaction are three separate controls.
2. Facial verification complements authentication; it should never independently authorize a payment.
3. Verification failures must not silently downgrade security or prevent legitimate settlement credits.

**Before moving forward, would you prefer Option A or B for facial verification?**

> I agree with option B, let's keep reauthentication mandatory for every withdrawal. Please log this decision and let's move to the next gate.

<details><summary>1 previous message</summary>

> I’ll log Option B as the rule for face checks, separate from mandatory reauthentication on every withdrawal. Then we’ll look at the next gate: what evidence the wallet needs before it credits a deposit.
</details>

**Decision logged — Gate 08A/B accepted.**

- Trusted devices are mandatory for customer-initiated money movements.
- Every withdrawal requires reauthentication, regardless of amount, device or risk classification.
- External facial matching with liveness applies to device enrollment, account recovery, destination changes and suspicious or high-value withdrawals.
- Biometric information remains outside our system.

Updated [ADR 08](./docs/decisions/08-withdrawal-security.md), [assumptions](./docs/assumptions.md), architecture, operations, data contracts and validation specifications.

---

# Gate 08C — External provider security

So far, we have protected money from unauthorized customer actions. Now we need to protect it from incorrect or fraudulent external instructions.

Let's start with **deposits**.

Imagine a customer has MXN 100. We receive a notification from the payment provider:

```json
{
  "transfer_id": "TX-123",
  "amount": 500,
  "currency": "MXN",
  "status": "CONFIRMED"
}
```

Should we immediately increase the customer's balance to MXN 600?

## Option A — Trust authenticated notifications

```text
Payment provider
       ↓
Verify digital signature
       ↓
Validate transfer and duplicates
       ↓
Credit wallet
```

We trust the authenticated notification as sufficient evidence of payment.

## Option B — Independently verify every deposit

```text
Payment provider
       ↓
Verify digital signature
       ↓
Persist notification
       ↓
Query provider for transaction status
       ↓
Validate customer, amount, currency and status
       ↓
Credit wallet
```

The notification tells us something happened. The additional query confirms what happened.

## Tradeoffs

| | A — Notification only | B — Additional verification |
|---|---|---|
| Credit speed | Faster | Slower |
| External requests | Fewer | More |
| Operational complexity | Lower | Higher |
| Compromised notification credentials | Greater exposure | Additional protection |
| Provider status API outage | Can continue crediting | Deposits remain pending |
| Fully compromised provider | Still exposed | Still exposed |

## My recommendation — Option B

Given our security priorities, I would accept a short delay before making deposited money available. This also aligns with [OWASP payment gateway guidance](https://cheatsheetseries.owasp.org/cheatsheets/Third_Party_Payment_Gateway_Integration_Cheat_Sheet.html).

The verification would happen asynchronously, without holding database locks.

| Scenario | Expected behavior |
|---|---|
| Confirmed deposit of MXN 500 | Balance becomes 600 |
| Same deposit received three times | Balance remains 600 |
| Provider verification unavailable | Balance remains 100; deposit pending |
| Notification says 500 but provider says 50 | Quarantine and investigate |
| Invalid signature | Reject and record security incident |

We would assume the existing payment integration supports authenticated transaction status queries. Building that integration itself remains outside the challenge scope.

## Key Learnings:

1. An authentic notification and a confirmed financial transaction are different guarantees.
2. Duplicate protection must operate on the underlying transfer ID, not just the notification ID.
3. Additional verification improves security but introduces an availability dependency.

**Would you choose Option B for every deposit, accepting a potential delay before the customer can spend the money?**

> why A would be not enough? I am concerned that in comparison of withdraw, users might need deposits to be fast. Imagine a user wants to place a bet but does not have funds, market are likely to change fast so user need the funds fast as well. It's something I am willing to give up, but would like to understand tradeoof of option A

Actually, **Option A can be enough**, provided we have the right guarantees from the payment provider.

Your observation about live betting changes the weight of this decision. A deposit is not just a financial operation; it can be a prerequisite for a time-sensitive purchase.

## 1. What does Option A protect us against?

Assuming proper implementation:

| Scenario | Protected? |
|---|---|
| Someone sends an unauthenticated deposit notification | ✅ |
| Someone modifies the notification amount in transit | ✅ |
| Provider sends the same deposit five times | ✅ |
| Two workers process the same deposit concurrently | ✅ |
| Provider confirms a deposit for a different customer than expected | ✅ |
| Provider's notification signing credentials are compromised | ❌ |
| Provider sends an authentic but incorrect confirmation | ❌ |

The last two scenarios are where Option B provides additional protection, assuming its verification channel remains trustworthy.

In fact, [Stripe documents processing successful payments through verified webhooks](https://docs.stripe.com/payments/payment-intents/verifying-status). Option A is not inherently an insecure architecture.

## 2. What are we actually risking?

Imagine the payment provider incorrectly confirms a deposit of MXN 1,000.

**Option A:**

1. We validate the authentic notification.
2. We credit MXN 1,000.
3. The user places a bet.
4. We subsequently discover the payment never succeeded.

Now we have financial exposure that requires reconciliation and potentially a business decision.

**Option B** could prevent this if the provider's transaction status API correctly reports that the payment failed.

However, if both provider systems report incorrect information, neither option protects us.

## 3. The performance tradeoff

Imagine the following hypothetical scenario — these are illustrative numbers, not benchmarks.

| Event | Option A | Option B |
|---|---:|---:|
| Deposit confirmation received | 0 ms | 0 ms |
| Local validation | 5 ms | 5 ms |
| Additional provider verification | — | 300 ms |
| Database transaction | 15 ms | 15 ms |
| **Funds available** | **20 ms** | **320 ms** |

The bigger concern is not necessarily those additional 300 ms. It is what happens when the provider's verification API becomes slow or unavailable during a major sporting event.

## 4. Option C — Immediate credit with asynchronous reconciliation

Considering your argument, I would introduce a third option.

```mermaid
flowchart TD
    A[Deposit notification] --> B[Authenticate and validate]
    B --> C{Valid and matching deposit?}
    C -->|No| D[Reject or investigate]
    C -->|Yes| E{Elevated risk?}
    E -->|Yes| F[Verify with provider first]
    F -->|Confirmed| G[Credit wallet]
    E -->|No| G
    G --> H[Funds immediately available]
    G --> I[Asynchronous reconciliation]
    I --> J{Discrepancy?}
    J -->|Yes| K[Alert Risk and Finance]
    J -->|No| L[Reconciled]
```

### Required conditions

- Authenticated, signed provider notifications.
- Provider contract establishing which payment status authorizes wallet credit.
- Matching amount, currency and expected customer reference.
- Database-enforced idempotency.
- Configurable individual and cumulative risk limits.
- Independent asynchronous reconciliation.
- Additional verification before crediting elevated-risk deposits.

### Comparison

| | A | B | C |
|---|---|---|---|
| Deposit speed | Excellent | Moderate | Excellent for routine deposits |
| Preventive protection | Good | Stronger | Risk-based |
| Provider API dependency | Low | High | Selective |
| Implementation complexity | Low | Medium | Higher |
| Financial exposure before reconciliation | Higher | Lower | Bounded by enforced limits |

## My revised recommendation

**Option C**, assuming the provider contract supports immediate credit from authenticated confirmations.

I would distinguish our security philosophy by operation:

- **Withdrawals:** prioritize prevention over speed.
- **Deposits:** prioritize speed within explicitly accepted financial risk limits.
- **Bet placement:** prioritize correctness and low latency.
- **Settlement:** prioritize correctness, recoverability and throughput.

One important limitation: asynchronous reconciliation detects discrepancies; it cannot prevent money from being spent before detection. That residual risk requires explicit acceptance from Risk and Finance.

## Key Learnings:

1. Option A is not inherently insecure; its suitability depends on the provider's guarantees.
2. Idempotency prevents duplicate credits, not incorrect financial information.
3. Deposit availability should have its own measurable latency objective, separate from bet placement.

**Would you prefer Option A with mandatory asynchronous reconciliation, or Option C with additional preventive checks for elevated-risk deposits?**

> I don't like option C, it brings a problem where users recieves the funds and then there is a reconsilation... but what happens if those funds were already committed in a bet or withdraw. Still stick on option A, log what we are giving up, next steps to cover that as future implementation as well and move to next

<details><summary>1 previous message</summary>

> I’ll record Option A and make the remaining risk explicit: a bad confirmation can still be discovered after the money has been spent. I’ll separate what we can prevent before credit from what Risk and Finance would have to resolve afterward. Then we’ll move to protecting the five-year financial record.
</details>

**Gate 08C — Option A accepted and documented.**

Deposits become immediately spendable once the authenticated provider confirmation passes our validation and the database transaction commits.

One important distinction: Option A also carries the risk you identified in Option C. We're explicitly accepting that exposure to prioritize deposit speed.

| Decision | Outcome |
|---|---|
| Independent provider verification | Not required |
| Duplicate protection | Mandatory |
| Immediate fund availability | Yes |
| Incorrect provider confirmation | Accepted financial risk |
| Funds already bet or withdrawn | Escalate to Risk and Finance; no automatic clawback |
| Future implementation | Evaluate independent verification before crediting funds |

Updated [ADR 08](./docs/decisions/08-withdrawal-security.md), [assumptions](./docs/assumptions.md), [operations](./docs/operations.md) and [future implementation specifications](./specs/implementation.md).

---

# Gate 08D — Financial data protection and immutability

The challenge requires immutable financial records retained for five years.

But let's consider a more sophisticated scenario:

**What happens if someone compromises an administrator's account and modifies the financial history directly in PostgreSQL?**

Our application-level validations would not necessarily protect us.

## Option A — PostgreSQL append-only ledger

```text
Application
    ↓
PostgreSQL
    ├── Wallet balances
    ├── Append-only ledger
    └── Automated backups
```

Application credentials can insert financial records but cannot update or delete them. Corrections require new entries.

The limitation is that sufficiently privileged database administrators can bypass these restrictions. [PostgreSQL role documentation](https://www.postgresql.org/docs/current/role-attributes.html).

## Option B — PostgreSQL + independent immutable archive

```mermaid
flowchart LR
    A[Application] --> B[(PostgreSQL)]
    B --> C[Asynchronous archive publisher]
    C --> D[S3 Object Lock]
    subgraph Separate AWS security account
        D --> E[Encrypted financial records]
    end
```

PostgreSQL remains our operational source of truth. We additionally preserve financial records in a separate AWS account using **S3 Object Lock in Compliance mode**.

Protected object versions cannot be overwritten or deleted during their retention period, even by the AWS account's root user. [AWS documentation](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html).

## Tradeoffs

| | A — PostgreSQL only | B — Independent archive |
|---|---|---|
| Implementation complexity | Low | Moderate |
| Infrastructure cost | Lower | Higher |
| Protection against application errors | Strong | Strong |
| Protection against privileged tampering | Limited | Stronger |
| Independent audit evidence | Limited | Yes |
| Placement latency | No external dependency | No synchronous external dependency |
| Operational overhead | Lower | Higher |

## My recommendation — Option B

Considering the financial nature of the system and the explicit immutability requirement, I would choose B.

However, there are three limitations we must address:

- **Archiving delay:** records could be compromised between the database commit and archival.
- **Encryption keys:** immutable records are useless if their encryption keys are lost.
- **Privacy:** we should archive financial facts using opaque identifiers, not customer identity documents, credentials or biometric information.

## Key Learnings:

1. Backups provide recovery; immutability provides protection against historical alteration.
2. Application-level immutability does not guarantee infrastructure-level immutability.
3. An independent archive provides evidence without becoming another transactional database.

**Would you agree with Option B?** If so, we should explore how to minimize the window between a financial transaction being committed and becoming independently protected.

> I think option A with not allowed updates is enough. Maybe we can focus on other strategies to keep access more limited and secure, the option B is good but at the end we get the same problem. What happen if there is a user with access to the s3, as I said our focus would be protect the accounts

<details><summary>1 previous message</summary>

> I’ll record PostgreSQL as the preferred design and keep the access policy open for review. I’ll also distinguish what a compromised account could read, what it could change, and who could grant themselves more access.
</details>

I agree with prioritizing account protection. Adding another storage system introduces another access boundary to secure and maintain.

However, there is one important distinction: someone with sufficient S3 permissions could **read sensitive information**, but with S3 Object Lock in Compliance mode, they could not modify or delete protected versions during retention, even with root privileges. [AWS documentation](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html).

PostgreSQL administrators could potentially bypass our restrictions. That's the residual risk we're accepting with Option A, subject to confirming the immutability requirements with Draftea.

I've recorded **PostgreSQL with an append-only ledger as our preferred approach** in [ADR 08](./docs/decisions/08-withdrawal-security.md).

# Gate 08E — Protecting privileged accounts

Our objective should be that **compromising one employee's account is insufficient to manipulate financial records or move money.**

## 1. Least privilege

Every workload and employee has only the permissions required for their responsibilities.

| Identity | Allowed | Prohibited |
|---|---|---|
| API | Authorized wallet operations | Modifying ledger history |
| Settlement worker | Settlement and refund operations | Customer withdrawals |
| Event publisher | Read and acknowledge outbox | Financial operations |
| Customer support | Masked customer information | Direct financial changes |
| Developers | Logs, metrics and dashboards | Standing production database access |
| Database migration role | Approved schema changes | Routine application usage |

No shared credentials between workloads.

## 2. Employee access strategies

| | Option A — Permanent restricted access | Option B — Just-in-time access |
|---|---|---|
| Access | Permanently assigned permissions | Granted temporarily when needed |
| Incident response | Faster | Requires approval |
| Stolen credentials | Immediate exposure within assigned permissions | Additional approval required for elevation |
| Operational complexity | Lower | Higher |
| Auditability | Good | More granular |

**I recommend Option B for sensitive production access.**

This follows AWS's [temporary elevated access guidance](https://docs.aws.amazon.com/singlesignon/latest/userguide/temporary-elevated-access.html).

### Example

An engineer needs to investigate a production incident.

```mermaid
flowchart TD
    A[Engineer authenticates] --> B[Hardware security key]
    B --> C[Request temporary access]
    C --> D[Provide reason and incident ID]
    D --> E{Independent approval}
    E -->|Rejected| F[Access denied]
    E -->|Approved| G[Scoped production access]
    G --> H[Record privileged activity]
    H --> I[Automatically terminate access]
```

The engineer receives only the permissions needed for that investigation, for example, read-only access for 30 minutes.

## 3. Additional security controls

- **Phishing-resistant MFA:** hardware security keys or FIDO2 for privileged employees.
- **Managed devices:** production access only from approved corporate devices.
- **Private infrastructure:** no publicly accessible database.
- **Separation of duties:** nobody approves their own elevated access or financial corrections.
- **Independent security logs:** administrators cannot erase the evidence of their own activity.
- **Temporary workload credentials:** avoid permanent infrastructure credentials.
- **Emergency access:** controlled, monitored and reviewed after every use.

## 4. One tradeoff worth discussing

Imagine it's 2 AM during a major sporting event. Our monitoring detects suspicious withdrawals, but the second engineer required to approve elevated access is unavailable.

I would distinguish **protective actions from financial actions**.

| Operation | Single authorized on-call engineer |
|---|---|
| Pause withdrawals | ✅ |
| Suspend compromised provider integration | ✅ |
| Inspect masked operational logs | ✅ |
| Release frozen funds | ❌ |
| Issue financial corrections | ❌ |
| Modify database permissions | ❌ |
| Rewrite ledger history | ❌ Never |

This provides rapid incident containment without giving one person authority to move money.

## Key Learnings:

1. Preventing unauthorized access and preventing historical modification are complementary controls.
2. An append-only ledger must also prevent unauthorized new entries.
3. Emergency containment should not require unrestricted administrative access.

**Would you agree with just-in-time privileged access, combined with single-person authority for emergency containment and mandatory independent approval for sensitive changes?**

> I agree with option B, allowing one engineer to take protective actions in case of an emergency makes sense. Let's keep independent approval for sensitive changes. Please log this decision and let's move to the next gate.

<details><summary>1 previous message</summary>

> I’ll log the distinction between stopping a payout and releasing one, including what happens if the provider already received it. Then I’ll open the next gate: how to measure the challenge’s 99.95% live-event availability target.
</details>

**Gate 08E — Option B accepted and documented.**

| Action | Authorization |
|---|---|
| Pause withdrawals | One authorized engineer |
| Isolate a compromised provider | One authorized engineer |
| Access production database | Temporary, independently approved access |
| Resume suspended operations | Independent approval |
| Release frozen funds or issue corrections | Independent approval |
| Rewrite financial history | Never permitted |

Updated [ADR 08](./docs/decisions/08-withdrawal-security.md), [architecture](./docs/architecture.md), [operations](./docs/operations.md) and [validation specifications](./specs/implementation.md).

All remain within their current page limits.

---

# Round 4 — Reliability, infrastructure and operations

We now need to determine how our architecture will meet the production requirements.

The upcoming decision gates will cover:

| Gate | Decision |
|---|---|
| 09 | Availability targets and measurement |
| 10 | Database high availability and disaster recovery |
| 11 | Cloud infrastructure and deployment strategy |
| 12 | Capacity planning and 10× bottlenecks |
| 13 | Observability, incident response and rollout |
| 14 | Monthly infrastructure costs |

## Gate 09 — What does 99.95% availability mean?

The challenge requires **99.95% bet placement availability during live events**.

However, it doesn't specify the measurement window. This is another ambiguity we need to resolve and document.

Imagine we have the following scenario:

| Traffic | Placement requests | Technical failures | Availability |
|---|---:|---:|---:|
| World Cup final | 1,000,000 | 1,000 | 99.90% |
| Other live events | 9,000,000 | 0 | 100% |
| **Total** | **10,000,000** | **1,000** | **99.99%** |

Did we meet the requirement? It depends.

### Option A — Measure each event independently

Every individual live event must achieve 99.95% availability.

**Advantages**
- Protects the experience during individual matches.
- Prevents successful events from hiding unsuccessful ones.

**Disadvantages**
- Particularly demanding for low-traffic events.
- A single infrastructure interruption could breach the objective for multiple simultaneous matches.

### Option B — Rolling 28-day availability

Measure all live-event placement requests over the preceding 28 days.

**Advantages**
- More stable measurement.
- Provides a practical error budget for operational decisions.
- Less sensitive to isolated failures during small events.

**Disadvantages**
- A catastrophic failure during an important match could be hidden by aggregate availability.

Google's [SRE guidance](https://sre.google/workbook/implementing-slos/) discusses these measurement windows and their tradeoffs.

## My recommendation — Option B with per-event monitoring

Use a rolling 28-day availability objective, complemented by individual event monitoring and alerts.

Importantly, **we measure whether the system successfully processed the request, not whether it accepted the bet.**

| Scenario | Counts as available? |
|---|---|
| Bet accepted | ✅ |
| Insufficient funds | ✅ |
| Odds changed — confirmation required | ✅ |
| Market legitimately closed | ✅ |
| Database unavailable | ❌ |
| Odds provider timeout | ❌ |
| Request rejected due to infrastructure saturation | ❌ |
| Internal server error | ❌ |

External dependency failures count against our availability because the customer experiences the failure regardless of who caused it.

## Key Learnings:

1. Availability and business acceptance are different metrics.
2. Aggregate availability can hide failures during critical matches.
3. Our availability definition will influence infrastructure redundancy, failover strategy and cost.

**Would you prefer the stricter Option A, or Option B with additional per-event monitoring and alerts?**

> I agree with option B with per-event monitoring and alerts. Please log the 28-day window in the assumptions as well and let's move to the next gate.

<details><summary>3 previous messages</summary>

> <details><summary>Ran a command, called a tool</summary>
>
> MCP tool call
>
> engram.mem_save
>
> ```json
> {
>   "title": "Adopt rolling 28-day live placement availability with per-event alerts",
>   "type": "decision",
>   "topic_key": "operations/placement-availability",
>   "content": "**What**: Gate 09 accepted Option B. Measure 99.95% availability over a rolling 28-day window of eligible live-event bet placement requests. Monitor and alert on each event separately. Record the window explicitly in assumptions and proceed to Gate 10 (database HA/DR).\n**Why**: Maintain a stable request-weighted availability objective without hiding a bad match from on-call responders.\n**Where**: docs/assumptions.md, docs/operations.md, specs/implementation.md."
> }
> ```
>
> ```text
> {"id":2010,"judgment_required":false,"project":"draftea_challenge","project_path":"/Users/eduzuniga/Development/draftea_challenge","project_source":"git_root","result":"Memory saved: \"Adopt rolling 28-day live placement availability with per-event alerts\" (decision)","sync_id":"obs-71762a50564266d6"}
> ```
>
> - Ran `git status --short; cat docs/assumptions.md docs/operations.md; rg -n '09|99\.95|28.day|10 proposed|failover|[Dd]isaster recovery|backup|28 rolling|p99' specs/implementation.md docs/architecture.md docs/decisions; wc -c ai/notes.md`
>
> </details>
>
> I’ll record the rolling 28-day window in assumptions and operations, then check that the examples count failures correctly. For Gate 10, I’ll separate a database failure in one availability zone from losing an entire AWS Region, since they need different recovery plans.
>
> <details><summary>Searched the web</summary>
>
> Searched the web for `'synchronously' in https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZSingleStandby.html`
>
> Searched the web for `site:docs.aws.amazon.com RDS PostgreSQL Multi-AZ DB clusters semisynchronous one writer and two readers acknowledgment commit ...`
>
> Searched the web for `https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Concepts.AuroraHighAvailability.html`
>
> </details>
</details>

> I'll stop you here, I think you added more decision gates that required for the challenge can we review this

<details><summary>1 previous message</summary>

> I’ll pause the design work and compare the proposed gates with the actual brief. I’ll keep this review read-only and separate what the challenge requires from what I added.
</details>

You're right. Reviewing the [original challenge brief](./Draftea%20Senior%20Backend%20Challenge_%20Wallet%20and%20Bet%20Settlement.html), I think we're overengineering the **design process**, particularly around security and infrastructure.

The challenge explicitly states:

> We grade decisions, not volume.

We also have a **4–6 hour time budget** and strict document limits.

# 1. What the challenge actually requires

There are nine questions our solution must answer.

| # | Required question | Status |
|---|---|---|
| 1 | Concurrent bets exceeding available balance | ✅ Designed |
| 2 | Placement timeout and client retries | ✅ Designed |
| 3 | Settlement of 500k bets and crash recovery | ✅ Designed and estimated |
| 4 | Duplicate, unordered and corrected results | ✅ Designed |
| 5 | Balance source of truth and reconstruction | ✅ Designed |
| 6 | Downstream events, ordering and schema evolution | ✅ Designed |
| 7 | What breaks first at 10× peak traffic? | 🟡 Incomplete |
| 8 | Code organization and rejected patterns | 🟡 Needs consolidation |
| 9 | What we deliberately decided not to build | 🟡 Needs consolidation |

The core architecture is largely defined. What we're missing is primarily consolidation, operational estimates and validation.

# 2. Which additional gates are actually necessary?

Looking at the gates I proposed:

| Gate | Required by challenge? | Recommendation |
|---|---|---|
| 09 · Availability measurement | Yes | Already discussed. Close it. |
| 10 · High availability and disaster recovery | Partially | Include a concise failure and recovery strategy. |
| 11 · Cloud infrastructure | Partially | Select justified components without another architecture round. |
| 12 · Capacity and 10× bottlenecks | **Yes, explicitly** | Discuss together. |
| 13 · Observability and incident response | Yes, at a high level | Consolidate into operations. |
| 14 · Monthly infrastructure cost | **Yes, explicitly** | Calculate based on selected infrastructure. |

**We don't need five additional decision gates.**

We need to cover these topics, but not necessarily debate each independently.

# 3. Current deliverables review

| Deliverable | Limit | Current situation |
|---|---:|---|
| README | 1 page | 🔴 Empty |
| Assumptions | 1 page | 🟡 At limit; 28-day decision pending documentation |
| Architecture | 6 pages | 🟡 Drafted; needs final diagrams and review |
| Data and events | 5 pages | 🟡 At limit |
| Operations | 3 pages | 🔴 At limit, still missing important content |
| Decision records | 5–8 | ✅ Eight created |
| Implementation specs | Unlimited | 🟡 Drafted |
| AI transcripts | Unlimited | 🔴 Pending original exports |
| AI notes | 1 page | Intentionally empty, reserved for you |
| Go proof | Optional | 🔴 Not implemented yet |

Our biggest concern is now **fitting the required information into the deliverables**, rather than adding more design decisions.

# 4. Where we went beyond scope

The security discussions were valuable because you specifically requested a Well-Architected solution. I would preserve our decisions but reduce their presentation.

| Topic | What we should retain |
|---|---|
| KYC and facial recognition | External dependency and authorization assumptions |
| Trusted devices | Security requirement and enforcement boundary |
| Employee access | Least privilege, temporary elevation and independent approval |
| Payment providers | Notification guarantees, idempotency and failure handling |
| Notifications | Event contract and freshness expectations |
| Infrastructure | Components, justification, scaling and recovery |

We should not design the internals of these external systems. The brief explicitly excludes several of them.

# 5. My revised working plan

## Remaining design round — Operations and capacity

One consolidated round covering:

- Infrastructure selection.
- Capacity calculations and the first 10× bottleneck.
- Availability and failure recovery.
- Rough monthly infrastructure cost.
- Rollout strategy.

I would prepare a proposal covering all five topics together, highlighting only decisions that materially affect our existing architecture.

## Validation round — Go and PostgreSQL

Focus on the riskiest financial invariants:

- Concurrent spending.
- Idempotency and lost responses.
- Transaction rollback.
- Ledger consistency and balance reconstruction.

No full application, HTTP server, cloud deployment or broker implementation.

## Final round — Submission review

- Consolidate and shorten documentation.
- Complete the README.
- Verify all nine mandatory questions.
- Validate page limits and diagrams.
- Review assumptions, decisions and evidence.
- Identify anything difficult to defend during the live session.

No additional ADRs.

## Key Learnings:

1. We have enough architectural decisions. We now need evidence and consolidation.
2. The remaining mandatory design gap is primarily capacity, failure recovery and cost.
3. Correctness under failure and architectural tradeoffs represent **45% of the evaluation**, making our PostgreSQL validation more valuable than additional infrastructure debates.

**My recommendation is to finish the design with one consolidated operations round, then move directly to Go validation and final submission review.**

I've paused all further work. No repository files were modified during this review.

> I agree with your revised plan. Please log the 28-day window in the assumptions and let's move to the consolidated operations round. We will review your proposal before moving to the Go validation.

<details><summary>3 previous messages</summary>

> I’ll record the 28-day window and prepare one operations proposal covering infrastructure, capacity, recovery, rollout and monthly cost. I’ll check the estimates against AWS pricing and the three-page limit, then stop for your review before Go validation.
>
> The 28-day assumption is in place. The cost model also highlights a tradeoff in our PostgreSQL-only audit design: at an assumed 400 accepted bets/s and 1.5 kB retained per bet, five years adds up to about 95 TB. I’ll show how that affects cost and what we’d need to measure before committing to the proposed sizing.
>
> I found a cost issue with the backup plan: Aurora copies a full snapshot when moving it to another Region. I’m pricing a continuously replicated recovery copy instead, with no second database server running until recovery. It reduces the potential gap in the records, but it still can’t guarantee zero loss if the entire Region disappears.
</details>

The **99.95% availability target over a rolling 28-day window, with per-event monitoring and alerts**, is now recorded in [assumptions.md](./docs/assumptions.md).

I've also prepared the [consolidated operations proposal](./docs/operations.md). Everything below remains open for our review.

# Consolidated operations round

## 1. Infrastructure

I recommend AWS managed services, primarily because we have six backend engineers responsible for development and production operations.

| Component | Proposed technology | Rationale |
|---|---|---|
| Application | ECS Fargate | Independent workload scaling without managing Kubernetes |
| Database | Aurora PostgreSQL | ACID transactions, managed storage and failover |
| Cache | ElastiCache for Valkey | High-volume balance reads |
| Settlement distribution | SQS Standard | Managed retries and workload distribution |
| Domain events | Amazon MSK | Managed Kafka with independent consumers |
| Traffic | Application Load Balancer | Traffic distribution and health checks |
| Monitoring | CloudWatch | Centralized metrics, logs and alarms |

One active AWS Region distributed across three availability zones. One database writer and a same-size failover replica.

We're deliberately avoiding active-active databases, Kubernetes and independently deployed domain microservices.

## 2. Capacity planning

### Expected traffic

| Workload | Quiet | Peak | Burst | 10× burst |
|---|---:|---:|---:|---:|
| Bets/s | 200 | 4,000 | 12,000 | 120,000 |
| Balance reads/s | 4,000 | 80,000 | 240,000 | 2,400,000 |

### Proposed initial sizing

| Component | Sizing hypothesis |
|---|---|
| API | 96 containers during burst |
| Settlement | 24 containers |
| Event publishers | 12 containers |
| Aurora | 2 × db.r7g.8xlarge |
| Valkey | 3 shards with 3 replicas |
| Kafka | 6 brokers |

These are starting points for capacity testing, **not validated performance results**.

### Settlement

| Scenario | Required throughput |
|---|---:|
| 500,000 bets, allowing 5 seconds for preparation | 8,637 bets/s |
| Three simultaneous markets totaling 700,000 bets | 12,091 bets/s |
| Proposed processing target | 15,000 bets/s |

The proposed target comes from 12 concurrent transactions processing 50 bets each, assuming a 40 ms processing cycle.

## 3. What breaks first at 10× traffic?

My hypothesis is **the PostgreSQL writer**, assuming application capacity and external provider quotas scale accordingly.

At 120,000 placements per second, our proposed 32-vCPU writer would have just 0.27 milliseconds of CPU time per placement, even before considering settlement and other workloads.

I would address this progressively:

1. Optimize database queries, indexes and connection budgets.
2. Reduce unnecessary writes and batch event publication.
3. Increase database capacity.
4. Introduce wallet-based database sharding if the previous measures are insufficient.

Sharding remains a future implementation, consistent with our original decision.

## 4. Availability and disaster recovery

| Failure | Proposed response |
|---|---|
| Application container failure | Replace unhealthy container |
| Database writer failure | Promote replica and resolve uncertain transactions using idempotency keys |
| Availability zone failure | Continue operating through surviving zones |
| Cache failure | Bounded database fallback and reduced background traffic |
| Kafka outage | Accumulate transactional outbox records |
| Settlement worker failure | Resume from PostgreSQL checkpoints |
| Data corruption | Point-in-time recovery |
| Entire AWS Region failure | Recover from secondary Region after financial verification |

For database failover within the active Region, I propose targeting **zero lost acknowledged transactions and recovery within 60 seconds**. AWS documents typical Aurora failover times below 60 seconds with an available replica, although we need to validate application-level recovery ourselves. [Aurora high availability](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Concepts.AuroraHighAvailability.html).

### Regional disaster recovery

I evaluated two approaches:

| | Single Region | Secondary storage-only Region |
|---|---|---|
| Monthly cost | Lower | Higher |
| Regional outage | Wait for recovery | Independent recovery path |
| Operational complexity | Lower | Moderate |
| Running secondary database server | No | No |
| Regional data-loss guarantee | None | Replication lag remains possible |

I recommend the second approach using [Aurora Global Database with a storage-only secondary](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database-attach.console.headless.html).

**Important limitation:** Cross-region replication is asynchronous. We cannot guarantee zero data loss during permanent regional destruction. We must prevent financial operations from resuming against an unverified balance history. [AWS disaster recovery documentation](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database-disaster-recovery.html).

## 5. Deployment and rollout

Use progressive deployments outside major sporting events:

```text
Backward-compatible database migration
                 ↓
        Deploy to 5% of traffic
                 ↓
         Validate indicators
                 ↓
              25%
                 ↓
         Validate indicators
                 ↓
             100%
```

Stop deployment on:

- Ledger inconsistencies.
- Increased technical failures.
- Placement latency exceeding targets.
- Settlement deadlines at risk.
- Security control regressions.

Rollback application versions, never committed financial transactions.

## 6. Estimated monthly infrastructure cost

Based on AWS on-demand pricing, using Northern Virginia as the illustrative primary Region, Oregon for recovery, 730 hours and 10 TB of database history.

| Component | Monthly USD |
|---|---:|
| [Aurora PostgreSQL](https://aws.amazon.com/rds/aurora/pricing/) | $10,644 |
| Regional disaster recovery | $4,800 |
| [ECS Fargate](https://aws.amazon.com/fargate/pricing/) | $2,595 |
| [ElastiCache](https://aws.amazon.com/elasticache/pricing/) | $1,531 |
| [MSK](https://aws.amazon.com/msk/pricing/) | $2,387 |
| [Load balancer](https://aws.amazon.com/elasticloadbalancing/pricing/) | $367 |
| Networking, monitoring, backups and SQS allowance | $3,000–6,000 |
| **Total** | **$25,300–28,300** |

This excludes third-party providers, taxes, support and shared platform security costs.

### A significant finding: five-year retention

Our PostgreSQL-only audit decision has an important financial consequence.

Assuming an average of 400 accepted bets per second, with 1.5 kB retained per bet including indexes:

| Period | Estimated accumulated storage per copy |
|---|---:|
| One month | 1.58 TB |
| One year | 18.9 TB |
| Five years | 94.6 TB |

At five years, using the proposed I/O-Optimized pricing and two Regions, **database storage alone could reach approximately $43,000 per month**.

This is a scenario estimate, not a forecast. We should measure actual retained record sizes and reassess the storage configuration as history grows.

---

## Deliverables updated

- [Assumptions](./docs/assumptions.md)
- [Architecture](./docs/architecture.md)
- [Data and events](./docs/data-and-events.md)
- [Operations](./docs/operations.md)
- [Implementation and validation specifications](./specs/implementation.md)

The operations document fits its three-page limit in both A4 and Letter rendering checks. No new ADRs were added. No Go implementation has started.

## Key Learnings:

1. The shared database writer is our most likely scaling constraint.
2. Multi-zone availability and regional disaster recovery solve different problems.
3. Five-year financial retention could eventually cost more than application compute.

**For our consolidated review, I would particularly challenge two aspects: whether the secondary Region justifies its additional cost and whether our PostgreSQL-only retention strategy remains appropriate given the projected storage growth.**

I'll wait for your feedback before proceeding to Go validation.

> Regarding the 5 years retention, what if we keep the most recent transactions in PostgreSQL and move older records to S3? What would be the tradeoffs and how much could we save?

I think this is a better approach for our use case. **We could reduce financial history storage costs by approximately 65–81%** while keeping recent transactions readily accessible.

This is known as **tiered storage** or a **hot/cold data architecture**.

Unlike our previous S3 proposal, we wouldn't maintain two complete copies of the financial history in different storage systems. We would move historical records out of PostgreSQL once they are no longer operationally necessary.

## 1. Proposed architecture

```mermaid
flowchart TD
    A[Wallet and betting operations] --> B[(PostgreSQL)]
    B --> C[Recent transactions: 6 months]
    B --> D[Current balances and active operations]

    C --> E[Monthly archival process]
    E --> F[Validate integrity and completeness]
    F --> G[(S3 immutable archive)]
    G --> H[Historical records: remaining 54 months]
    G --> I[Amazon Athena]
    I --> J[Audits and historical queries]

    F --> K[Remove archived PostgreSQL partitions after verification]
```

| Data | PostgreSQL | S3 |
|---|---|---|
| Current wallet balances | ✅ | |
| Recent financial transactions | ✅ | |
| Open bets | ✅ | |
| Pending withdrawals and winnings | ✅ | |
| Unresolved disputes | ✅ | |
| Financial deduplication keys | ✅ | |
| Archived financial transactions | | ✅ |
| Historical settlement records | | ✅ |

## 2. How much could we save?

Using our existing assumptions:

- 400 accepted bets/s on average.
- 1.5 kB retained per bet, including indexes.
- 1.58 TB of additional history per month.
- Approximately 94.6 TB after five years.
- Two AWS Regions for recovery.
- No compression savings assumed.

### Storage prices

| Storage | Price per GB/month |
|---|---:|
| Aurora PostgreSQL I/O-Optimized | $0.225 |
| S3 Standard | $0.022–0.023 |
| S3 Glacier Instant Retrieval | $0.004 |

Sources: [AWS Aurora pricing](https://aws.amazon.com/rds/aurora/pricing/) and [AWS S3 pricing](https://aws.amazon.com/s3/pricing/).

### Estimated monthly storage cost at the end of year five

| Strategy | PostgreSQL | S3 | Total/month | Savings |
|---|---:|---:|---:|---:|
| PostgreSQL only | $42,574 | $0 | **$42,574** | — |
| 12 months + S3 Standard | $8,515 | $3,433 | **$11,947** | 72% |
| 6 months + S3 Standard | $4,257 | $3,849 | **$8,106** | 81% |
| 3 months + S3 Standard | $2,129 | $4,057 | **$6,186** | 85% |
| 6 months + Glacier Instant | $4,257 | $681 | **$4,939** | 88% |

With six months in PostgreSQL and S3 Standard, we could save approximately **$34,467 per month, or $413,600 annually**, at the five-year storage volume.

A more conservative scenario, where only 80% of older data is eligible for migration, still saves approximately **$27,550 per month**.

These are gross storage savings, excluding archival processing, transfers, queries and operational costs. They are not savings against our initial monthly infrastructure estimate.

## 3. What are the tradeoffs?

| Dimension | PostgreSQL only | PostgreSQL + S3 |
|---|---|---|
| Storage cost | High and continuously growing | Significantly lower |
| Recent transaction queries | Fast | Fast |
| Historical queries | Direct SQL | Separate query path |
| Operational complexity | Lower | Higher |
| Database maintenance | Increasing workload | Smaller operational dataset |
| Historical immutability | Database permissions | Additional S3 Object Lock protection |
| Balance reconstruction | Single storage system | Requires checkpoints and archived history |
| Disaster recovery | Larger database to recover | Smaller operational database, separate archive recovery |

The main disadvantage is that **historical operations become more complicated**.

## 4. How do we guarantee that money remains correct?

This is the most important architectural consideration.

Imagine a customer has the following history:

| Period | Net movement |
|---|---:|
| Archived transactions | +MXN 1,000 |
| Recent deposits | +MXN 500 |
| Recent bets | −MXN 200 |
| **Current balance** | **MXN 1,300** |

We should not query S3 every time we need to reconstruct the customer's operational balance.

Instead, we introduce **verified balance checkpoints**.

```text
Last verified checkpoint:  MXN 1,000
Last ledger sequence:      850

Subsequent transactions:
  #851 Deposit             +500
  #852 Bet                 -200

Reconstructed balance:     MXN 1,300
```

The checkpoint allows us to reconstruct recent balances efficiently. The archived ledger still allows an auditor to independently verify the checkpoint itself.

### Archival safety rules

Before removing any historical PostgreSQL partition:

1. Export eligible records to encrypted S3 files.
2. Verify record counts, monetary totals, checksums and ledger sequences.
3. Verify both regional copies and their retention protection.
4. Create and validate balance checkpoints.
5. Confirm historical records can be retrieved.
6. Only then remove the archived partition through a controlled process.

Any failure stops the archival process without removing the source records.

Importantly, Aurora storage costs decrease when physical storage is reclaimed, not simply when individual rows are deleted. Monthly partitioning helps us achieve this on supported Aurora versions. [AWS storage management documentation](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Managing.Performance.html).

## 5. S3 Standard vs Glacier

| | S3 Standard | Glacier Instant Retrieval |
|---|---|---|
| Storage cost | Low | Very low |
| Retrieval latency | Milliseconds | Milliseconds |
| Per-GB retrieval fees | No | Yes |
| Minimum storage duration | None | 90 days |
| Best suited for | Historical queries and reporting | Rarely accessed records |

I would initially choose **S3 Standard with Apache Parquet**, using Amazon Athena for historical SQL queries. Parquet also gives us opportunities to reduce storage and query costs through compression and selective column reads. [AWS Athena optimization guidance](https://docs.aws.amazon.com/athena/latest/ug/performance-tuning-data-optimization-techniques.html).

We could introduce Glacier later if actual access patterns justify it.

## My recommendation

| Decision | Recommendation |
|---|---|
| Operational retention | 6 months in PostgreSQL |
| Historical retention | Remaining 54 months in S3 Standard |
| Archival frequency | Monthly |
| File format | Apache Parquet |
| Historical queries | Amazon Athena |
| Immutability | S3 Object Lock in Compliance mode |
| Financial integrity | Verified balance checkpoints and archival manifests |
| Future optimization | Glacier Instant Retrieval |

This also gives us another reason to introduce S3 beyond security: **cost efficiency and operational scalability**, while preserving our existing account protection decisions.

## Key Learnings:

1. Five-year financial retention does not require five years of online transactional storage.
2. The archive becomes part of our financial source of truth, not merely a backup.
3. Tiered storage reduces costs but introduces an additional financial integrity process that must be validated.

**Would you agree with six months in PostgreSQL and the remaining 54 months in S3 Standard, leaving Glacier as a future optimization?**

> I agree with 6 months in PostgreSQL and the remaining 54 months in S3 Standard. Please log this decision, leave Glacier as a future implementation and update the cost estimates. Let's review the secondary region now.

<details><summary>1 previous message</summary>

> I’ll update the retention decision and cost model, then separate two costs that are easy to mix up: keeping a second archive copy and keeping recent wallet data ready for regional recovery. I’ll leave the secondary Region undecided for your review.
</details>

## 1. Retention decision — accepted ✅

I've updated the [decision record](./docs/decisions/08-withdrawal-security.md), [data model](./docs/data-and-events.md), assumptions, architecture and [cost estimates](./docs/operations.md).

| Period | Storage |
|---|---|
| Months 1–6 | PostgreSQL |
| Months 7–60 | S3 Standard with Object Lock |
| Future implementation | S3 Glacier Instant Retrieval |

**Estimated monthly storage savings at year five**, assuming two regional copies:

| Strategy | Monthly cost |
|---|---:|
| PostgreSQL only | $42,574 |
| PostgreSQL + S3 | $8,106 |
| **Savings** | **$34,468 (~81%)** |

These are storage-only estimates, assuming all eligible historical data moves successfully. [Aurora pricing](https://aws.amazon.com/rds/aurora/pricing/) · [S3 pricing](https://aws.amazon.com/s3/pricing/)

## 2. Secondary Region — review

First, let's distinguish two scenarios.

- **A database server or availability zone fails:** our proposed primary Region already has a failover replica.
- **An entire AWS Region becomes unavailable:** this is what the secondary Region addresses.

### What options do we have?

| Option | Strategy | Total monthly infrastructure at year five |
|---|---|---:|
| A | Single Region | $22.3–25.3k |
| B | Replicate only S3 history | $24.3–27.3k |
| **C** | **Replicate S3 and Aurora storage, without running database compute** | **$29–32k** |
| D | Same as C, with a running database replica | $33.2–36.2k |

### Option C — my recommendation

```text
PRIMARY REGION                  SECONDARY REGION

API + Workers                   Not running
      │
Aurora PostgreSQL ────────────► Aurora storage
      │                         No database server
      │
S3 Standard ──────────────────► S3 Standard
```

If the primary Region fails:

1. Prevent the original system from processing money.
2. Start the secondary database server.
3. Deploy the application infrastructure.
4. Reconcile financial transactions.
5. Resume operations when safe.

AWS calls this a [headless secondary cluster](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database-attach.console.headless.html).

### C versus D

| | C — Storage only | D — Running replica |
|---|---|---|
| Recovery speed | Slower | Faster database recovery |
| Additional annual cost over C | — | ~$50,361 |
| Application recovery required | Yes | Yes |
| Guaranteed zero data loss | No | No |

## Key Learnings:

1. **Faster recovery does not necessarily mean safer money.** Both options use [asynchronous replication](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database-disaster-recovery.html).

2. Imagine a user has $100, successfully bets $80, and immediately afterward the primary Region fails. The secondary might still show $100. We cannot allow another withdrawal or bet until that discrepancy is resolved.

3. If we require guaranteed zero loss even after permanent regional destruction, we need synchronous cross-region durability, introducing additional latency and availability tradeoffs.

**My recommendation is C for a six-engineer team**, prioritizing financial correctness over immediate regional recovery.

However, before accepting it, I would like to challenge one assumption with you: **during a complete regional outage, are we willing to temporarily stop betting and withdrawals, potentially for hours, rather than risk processing money against an incomplete financial history?**

> I agree with option C, I am willing to stop operations rather than risk people's money. However, how do we reconcile the missing transactions if the primary region is permanently lost?

<details><summary>1 previous message</summary>

> I’ll record Option C and check what evidence survives permanent loss of the primary Region. The key distinction is whether we can prove a transaction happened, not just whether we can restart the database.
</details>

This is the most important limitation of Option C. **We cannot guarantee recovery of every missing transaction if the primary Region is permanently lost.** Stopping operations prevents further damage, but doesn't recover missing information.

I've logged Option C as accepted, including your preference for financial correctness over availability.

## 1. What can we reconcile?

It depends on whether another system has independent evidence of the transaction.

| Transaction | Recovery source | Recoverable? |
|---|---|---|
| Deposit | Payment provider records | Yes, with sufficient evidence |
| Withdrawal | Payment provider records | Yes, with sufficient evidence |
| Bet placement | Internal database | Not guaranteed |
| Settlement | Accepted bets and provider results | If both survive |
| Internal adjustment | Internal ledger | Not guaranteed |

For example, we could request a complete transaction report from the payment provider, compare it against our recovered ledger and restore verified missing entries without duplicating payments.

## 2. Where does this approach fail?

Imagine this scenario:

```text
12:00:00.000  Balance: $100 in both Regions
12:00:00.100  User places an $80 bet
12:00:00.150  Primary commits the transaction
12:00:00.160  User receives confirmation
12:00:00.170  Primary Region permanently disappears
12:00:00.200  Replication never completes
```

The secondary Region contains:

- Balance: $100
- No bet
- No debit
- No missing ledger sequence

Even worse, the odds provider can confirm that it authorized the bet, but **authorization doesn't prove that we committed it**.

We cannot distinguish this scenario from one where the transaction legitimately rolled back.

[AWS explicitly documents this limitation of asynchronous replication.](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database-disaster-recovery.html)

## 3. How could we solve it?

I see two realistic approaches.

### Option C1 — Accept the residual risk

Keep our existing architecture.

- Reconcile everything supported by independent evidence.
- Escalate unresolved discrepancies to Risk and Finance.
- Never reopen financial operations against unverified balances.

**Tradeoff:** Lower cost and latency, but potentially indefinite downtime and unrecoverable transactions.

### Option C2 — Require synchronous cross-region durability

Before considering a financial transaction successful, ensure its committed state is durably recorded outside the primary Region.

```text
User places bet
       ↓
Execute financial transaction
       ↓
Persist commit in both Regions
       ↓
Confirm success to user
```

If remote durability cannot be established, we must not confirm success or allow dependent financial effects. Ambiguous outcomes require resolution using the original transaction ID.

[PostgreSQL supports synchronous replication](https://www.postgresql.org/docs/current/warm-standby.html), although this would require reconsidering our current Aurora Global Database deployment.

| Criterion | C1 | C2 |
|---|---|---|
| Financial transaction latency | Lower | Higher |
| Infrastructure cost | Lower | Higher |
| Regional network failure | Can continue locally | May block transactions |
| Guaranteed survival of acknowledged commits after one Region is lost | No | Yes, with correctly enforced synchronous durability |
| Operational complexity | Lower | Higher |

## My recommendation

I would challenge our original decision and explore **C2 for financial transactions**.

The challenge explicitly states:

> Money is never lost, created, or paid twice.

I consider that requirement more important than our infrastructure savings. However, we must investigate the impact on our **400 ms p99 placement target**, settlement throughput and infrastructure costs before committing to C2.

I've documented the limitation in [operations.md](./docs/operations.md) and added the corresponding failure scenarios to our [validation specifications](./specs/implementation.md).

## Key Learnings:

1. Reconciliation requires independent evidence; it cannot recreate information that no longer exists.
2. Disaster recovery and zero data loss are different architectural guarantees.
3. We can keep a passive secondary Region without necessarily requiring a second application fleet, but we need stronger durability guarantees for money.

**Would you like to explore how we could achieve C2 while preserving as much of our current PostgreSQL architecture as possible?**

> We can just loog the assumpiton and leave that case to analize after getting out from the challengue scope.

Logged. **Option C remains accepted**, with no changes to our architecture or cost estimates.

- [Assumptions](./docs/assumptions.md): Committed financial history remains recoverable after a regional outage.
- [Operations](./docs/operations.md): Financial operations remain suspended until integrity is verified.
- [Future work](./specs/implementation.md): Permanent regional destruction before replication is explicitly deferred beyond the challenge scope.

All affected documents remain within their page limits.

## Key Learnings:

1. We accept downtime, not financial inconsistency.
2. Permanent loss of unreplicated transactions remains a documented limitation, not a solved guarantee.

> Let's review what is left ibefore moving to the Go validation.

<details><summary>1 previous message</summary>

> I’ll compare the current files with the brief and separate anything that affects the Go tests from work that can wait until submission. I’ll keep this review read-only.
</details>

I reviewed the original challenge against our current repository. **We are almost ready for Go validation.** I don't think we need any additional architecture rounds.

## 1. Current progress

| Area | Status |
|---|---|
| Project configuration | ✅ Complete |
| Architecture and component boundaries | ✅ Designed |
| Wallet consistency and concurrency | ✅ Accepted |
| Odds reservation and market closure | ✅ Accepted |
| Settlement and corrections | ✅ Accepted |
| Balance caching and notifications | ✅ Accepted |
| Events and messaging | ✅ Accepted |
| Security and access controls | ✅ Accepted |
| Availability and monitoring | ✅ Accepted |
| Retention and regional recovery | ✅ Accepted |
| Consolidated operations | 🟡 Final review |
| Go validation | ⏳ Pending |
| Submission preparation | ⏳ Pending |

## 2. What remains before Go

We should close the [operations proposal](./docs/operations.md) in one consolidated review.

| Topic | Current proposal |
|---|---|
| Infrastructure | ECS Fargate, Aurora PostgreSQL, Valkey, MSK and SQS |
| Capacity | Independently scaled workloads, prewarming before matches |
| 10× growth | PostgreSQL writer as the expected first bottleneck |
| Deployment | Canary releases and backward-compatible migrations |
| Monthly cost | $25.1–28.1k at month six; $29–32k at year five |

These are estimates and proposals, not measured performance results.

One important limitation remains documented: **settling a winning bet and making its winnings spendable are different milestones** because of our confirmation window.

## 3. Proposed Go validation

The challenge explicitly rewards the smallest implementation that proves the riskiest decisions. I recommend focusing on our financial transaction boundary.

| Test | What we demonstrate |
|---|---|
| Two simultaneous bets exceeding the balance | No overspending |
| Simultaneous bet and withdrawal | Shared spending invariant |
| Concurrent duplicate requests | Idempotency |
| Lost response followed by retry | No duplicate debit |
| Failure immediately before commit | Atomic rollback |
| Different wallets under concurrency | Row-level isolation |
| Ledger reconstruction | Balance integrity and money conservation |

I also identified two minor test-specification inconsistencies to correct before implementation: generic spending declines versus specific rejection reasons, and event uniqueness per expected event rather than one total outbox record.

Go and PostgreSQL are already installed locally. No additional infrastructure is required.

## 4. What remains after Go

| Deliverable | Current size | Limit |
|---|---:|---:|
| Assumptions | 1 page | 1 |
| Architecture | 4 pages* | 6 |
| Data and events | 5 pages | 5 |
| Operations | 3 pages | 3 |
| Decisions | 8 records | 5–8 |
| README | Empty | 1 page |

*Architecture still requires verification with rendered Mermaid diagrams.*

We also need to:

- Complete the context diagram and review architectural omissions.
- Write the README with exactly five key decisions and three risks.
- Document validation results and limitations.
- Include original, unedited AI transcripts.
- Complete the final submission and Git review.

`ai/notes.md` remains empty and exclusively yours.

## Key Learnings:

1. We have reached the maximum number of decision records. No additional ADRs are necessary.
2. Our greatest remaining opportunity is demonstrating financial correctness through executable evidence rather than expanding the design.

**My recommendation:** let's review infrastructure sizing, scaling and deployment together, close operations, and then start Go validation.

> I agree, let's review infrastructure sizing, scaling and deployment together before moving to Go validation. Please explain the proposal and tradeoffs in simple terms.

The proposal follows our original architectural decision: **one modular monolith, independently scaled by workload, without introducing the operational complexity of multiple microservices.**

There are three things we need to review: what infrastructure we need, how we scale it, and how we safely release changes.

# 1. Infrastructure sizing

This is what our production environment would look like.

```text
                 Mobile / Web
                      │
                Load Balancer
                      │
        ┌─────────────┴─────────────┐
        │       ECS Fargate         │
        │                           │
        │  API         × 96         │
        │  Settlement  × 24         │
        │  Publisher   × 12         │
        └─────────────┬─────────────┘
                      │
       ┌──────────┬───┴──────┬──────────┐
       │          │          │          │
   PostgreSQL   Valkey      SQS       Kafka
       │
   S3 Archive
```

The numbers represent **proposed burst capacity**, not resources running permanently.

### Compute — ECS Fargate

Each application container would initially receive 2 vCPUs and 4 GB of memory.

| Workload | Burst containers | Responsibility |
|---|---:|---|
| API | 96 | Bets, deposits, withdrawals and balance queries |
| Settlement | 24 | Processing results and payouts |
| Publisher | 12 | Publishing events and distributing jobs |
| **Total** | **132** | |

All containers run the same Go application in different modes.

### Why Fargate instead of Kubernetes?

| | ECS Fargate | Kubernetes |
|---|---|---|
| Operational complexity | Lower | Higher |
| Infrastructure control | Less | More |
| Portability | Lower | Higher |
| Cost optimization flexibility | Lower | Higher |
| Suitable for six engineers | Excellent | Depends on experience |

**My recommendation: Fargate.** We are six backend engineers responsible for development and operations. I would rather spend our engineering capacity protecting financial transactions than managing container infrastructure.

[AWS Fargate documentation](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html)

### Database, cache and messaging

| Component | Proposed sizing | Purpose |
|---|---|---|
| Aurora PostgreSQL | 1 writer + 1 failover instance, 32 vCPUs each | Financial transactions |
| Valkey | 3 shards + 3 replicas | Balance cache |
| Kafka (MSK) | 6 brokers | Downstream events |
| SQS | Managed queues | Settlement distribution |
| S3 Standard | Growing with transaction history | Financial archive |

These are starting estimates that require load testing, not demonstrated production capacity.

# 2. Scaling strategy

Imagine a World Cup final.

| Scenario | Bets/sec | Balance reads/sec |
|---|---:|---:|
| Quiet weekday | 200 | 4,000 |
| Match underway | 4,000 | 80,000 |
| Goal scored | 12,000 | 240,000 |

During a goal, we could receive **252,000 requests per second**.

With 96 API containers:

```text
252,000 / 96 = 2,625 requests/sec per container
```

That's the capacity each container would need to demonstrate, assuming evenly distributed traffic and excluding other operations.

## How should we scale?

### Option A — Reactive autoscaling

Increase capacity when traffic increases.

```text
Goal scored → Traffic increases → Alarm → Start containers
```

**Advantages**
- Lower idle infrastructure costs.
- Automatically responds to unexpected demand.

**Disadvantages**
- New containers take time to become available.
- Our traffic burst might be over before scaling finishes.

Standard ECS metrics are reported at one-minute intervals, which is particularly relevant because our expected burst lasts approximately 60 seconds. [AWS autoscaling documentation](https://docs.aws.amazon.com/AmazonECS/latest/developerguide/service-auto-scaling.html)

### Option B — Scheduled scaling

Increase capacity before important sporting events.

```text
19:30  Increase capacity
20:00  Match starts
20:25  Goal scored — capacity already available
22:00  Match finishes
22:30  Reduce capacity after pending work finishes
```

**Advantages**
- Prepared for sudden traffic.
- More predictable performance.

**Disadvantages**
- Pay for resources even when traffic is lower than expected.
- Requires knowledge of upcoming events.

### Option C — Hybrid scaling ⭐

Combine both strategies.

- Schedule additional capacity before matches.
- Automatically increase capacity if demand exceeds expectations.
- Reduce capacity after traffic decreases and pending work finishes.

Using our current pricing assumptions, running 132 containers instead of the modeled average of 36 costs approximately **$9.48 extra per hour in Fargate compute**.

I consider that a reasonable tradeoff to protect availability during an important match.

## Independent scaling by workload

This is where our modular monolith architecture becomes particularly useful.

| Situation | What we scale |
|---|---|
| Goal scored | API containers |
| Multiple markets close | Settlement containers |
| Kafka recovers after an outage | Publisher containers |
| Balance queries increase | API and cache capacity |
| Database becomes overloaded | Limit concurrency and address database capacity |

We don't need to scale every component whenever one experiences additional demand.

# 3. The biggest limitation: PostgreSQL

Adding application containers does not necessarily increase database capacity.

Imagine a supermarket:

- We have 100 employees helping customers.
- We have only one checkout counter.
- Hiring another 100 employees won't solve the checkout bottleneck.

Our PostgreSQL writer is that checkout counter, although it can process many transactions concurrently.

### How we protect it

- Limit database connections per workload.
- Reserve capacity for financial transactions.
- Limit simultaneous settlement batches.
- Cache background balance queries.
- Reduce nonessential traffic before compromising financial correctness.

### Settlement example

For a market containing 500,000 bets, we need to settle 475,000 within 60 seconds.

Assuming five seconds for preparation:

```text
475,000 / 55 = 8,637 settlements/sec
```

Our proposed processing model:

```text
12 simultaneous batches
50 bets per batch
40 ms per batch

12 × 50 / 0.040 = 15,000 settlements/sec
```

However, look at how sensitive this is to database performance:

| Batch duration | Settlement throughput |
|---|---:|
| 40 ms | 15,000/sec |
| 60 ms | 10,000/sec |
| 80 ms | 7,500/sec |
| 100 ms | 6,000/sec |

At 80 ms, we would already miss the target for a fully loaded market.

**This is why we should not blindly increase settlement workers.** More concurrency could make the database slower, affecting both settlement and live betting.

At 10× traffic, our mitigation strategy remains the one we previously discussed: optimize and increase database capacity first, then consider wallet-based sharding as future work.

# 4. Deployment strategy

We have three principal alternatives.

| Strategy | How it works | Main disadvantage |
|---|---|---|
| Rolling deployment | Gradually replaces existing containers | Less precise control over customer exposure |
| Blue/green | Creates a complete second environment and switches traffic | Higher temporary infrastructure cost |
| Canary | Exposes a small percentage of traffic to the new version first | More deployment coordination |

## My recommendation: staged canary deployment

Imagine we release version 2 of our betting application.

| Stage | Version 1 | Version 2 |
|---|---:|---:|
| Initial | 100% | 0% |
| First exposure | 95% | 5% |
| Expanded exposure | 75% | 25% |
| Completed | 0% | 100% |

We monitor each stage before proceeding.

For API traffic, we can use [weighted load balancer routing](https://docs.aws.amazon.com/elasticloadbalancing/latest/application/rule-action-types.html). For settlement and publisher workers, we gradually introduce new containers instead of routing HTTP percentages.

### When do we stop a deployment?

- A ledger inconsistency is detected.
- A transaction is duplicated.
- Placement latency exceeds our target.
- Technical errors increase.
- Settlement deadlines become endangered.

### What happens if we need to roll back?

This is particularly important for financial systems.

Imagine version 2 introduces a new database column.

**Incorrect approach:**

```text
Remove old column → Deploy new application → Discover bug
```

Version 1 can no longer operate correctly.

**Recommended approach — Expand and Contract:**

```text
1. Add the new column.
2. Keep the old column.
3. Deploy compatible application versions.
4. Verify the new version.
5. Remove the old column in a future release.
```

This allows us to return to the previous application version without immediately reversing database changes.

**We roll back application code, never committed financial transactions.** Incorrect financial movements require authorized compensating entries.

# 5. Infrastructure cost

Our consolidated estimate remains:

| Period | Estimated monthly cost |
|---|---:|
| Month 6 | $25,100–28,100 |
| Year 5 | $29,000–32,000 |

Including our accepted secondary Region strategy and tiered financial retention, but excluding external provider costs and other previously documented exclusions.

# 6. Consolidated recommendation

| Area | Recommendation | Accepted tradeoff |
|---|---|---|
| Hosting | ECS Fargate | Less infrastructure control |
| Scaling | Scheduled + reactive | Some idle capacity |
| Application | Independent workload pools | Coordinated releases |
| Database | Single writer with failover | Shared bottleneck |
| Settlement | Bounded concurrency | Cannot scale workers indefinitely |
| Deployment | Staged canary | More release coordination |
| Database changes | Expand and Contract | Temporary schema complexity |
| Rollback | Compatible code rollback | Financial corrections handled separately |

## Key Learnings:

1. Scaling application containers is considerably easier than scaling financial writes.
2. Preparing for predictable sporting events is preferable to waiting for traffic spikes.
3. Deployment safety is as important as transaction safety.
4. Our capacity calculations are hypotheses. Go concurrency tests will demonstrate correctness, not production throughput.

**My recommendation is to accept this consolidated proposal as our operational baseline.** I would particularly like your opinion on hybrid scaling and staged canary deployments before we close the design phase.

> I agree with the hybrid scaling and staged canary deployment. Please log these decisions and let's move to the Go validation.

<details><summary>2 previous messages</summary>

> I’ll record hybrid scaling and staged canaries, then build the Go proof against an isolated PostgreSQL instance. I’ll test the financial guarantees directly and keep the results separate from our capacity estimates.
>
> <details><summary>Edited 3 files, ran 5 commands, called 4 tools</summary>
>
> MCP tool call
>
> engram.mem_context
>
> ```json
> {}
> ```
>
> ```text
> {"project":"draftea_challenge","project_path":"/Users/eduzuniga/Development/draftea_challenge","project_source":"git_root","result":"## Memory from Previous Sessions\n\n### Recent Sessions\n- **draftea_challenge** (2026-12-12 15:11:43) [95 observations]\n\n### Recent Observations\n- [session_summary] **Session summary: draftea_challenge**: ## Goal\nReview the combined infrastructure sizing, scaling and rollout proposal in plain English before starting the Go validation.\n## Instructions\n- Discuss tradeoffs together, no extra gates. Pause for feedback before Go. Preserve ai/notes.md empty and do not reopen deferred cases.\n## Discoveries\n...\n- [discovery] **Distinguish staged HTTP traffic from worker rollout**: **What**: The proposed 5% → 25% → 100% HTTP rollout requires explicit traffic-weight changes; the built-in ECS canary is one configured percentage then the remainder. SQS consumers and database outbox publishers do not receive percentage-based HTTP routing. Start with one new worker and increase tas...\n- [session_summary] **Session summary: draftea_challenge**: ## Goal\nReview what is left before Go validation against the original brief. No implementation or edits requested.\n## Instructions\n- One consolidated operations review, then wait for user approval. No additional ADRs or separate decision gates. Keep ai/notes.md untouched. No analysis of permanent re...\n- [discovery] **Identify two Go proof assertions to align with the design**: **What**: Pre-Go review found a specific insufficient-funds result in the test prompt despite the generic decline defined for the guarded UPDATE, and a single event-intent assertion that could be misread as exactly one total outbox row rather than one per expected fact. \n**Why**: Tests should check ...\n- [session_summary] **Session summary: draftea_challenge**: ## Goal\nLog the recoverability assumption, keep Option C, and defer permanent primary Region loss before replication beyond the challenge.\n## Instructions\n- No further analysis of this case now. Stop financial operations if history is unverified. Preserve ai/notes.md empty. Wait for the user's appro...\n- [session_summary] **Session summary: draftea_challenge**: ## Goal\nRecord accepted secondary Region Option C and explain what reconciliation can and cannot recover after permanent primary Region loss.\n## Instructions\n- User explicitly prefers stopping operations to risking customer balances. Keep this in the consolidated operations discussion; do not move t...\n- [bugfix] **Fit permanent Region loss into the one-page assumptions**: **What**: Kept the rolling 28-day assumption and added the permanent loss question with a financial stop rule. Condensed text so the extra row remains on one page on Letter and A4.\n**Why**: The new assumption overflowed Letter during the source print check.\n**Where**: docs/assumptions.md.\n**Learned*...\n- [discovery] **Distinguish replayable external transfers from invisible missing bets**: **What**: A permanent loss after local bet commit but before asynchronous replication can leave an identical recovery copy to a pre-commit rollback. The provider's odds/admission grant precedes commit. A complete, independent payment report can support transfer reconciliation, but a correct-looking ...\n- [decision] **Defer permanent loss of unreplicated commits beyond the challenge**: **What**: Retain approved Option C (replicate archive and Aurora storage without standby compute). For the challenge assume committed financial history remains recoverable after an outage. Explicitly defer analysis of a primary Region permanently destroyed before replication until after the challeng...\n- [session_summary] **Session summary: draftea_challenge**: ## Goal\nRecord the accepted 6-month PostgreSQL plus 54-month S3 Standard history policy; defer Glacier, update costs, and discuss secondary Region choices before Go.\n## Instructions\n- Keep the review collaborative, no new ADR or separate gate. User has not chosen a secondary Region. Never write ai/n...\n- [bugfix] **Fit the regional cost comparison within the operations cap**: **What**: Condensed the recovery drill and pricing text while keeping the cumulative four-option cost table. Operations now prints on three pages on both Letter and A4 at 11pt with 0.65in margins.\n**Why**: The added cost table originally spilled one line onto a fourth Letter page.\n**Where**: docs/op...\n- [architecture] **Specify verified cutover for five-year ledger history**: **What**: Drafted implementation of the approved 6+54 month split: export sealed PostgreSQL partitions to locked S3 Standard Parquet, verify versions and reconcile each configured copy, publish checkpoint and manifest before independent partition retirement. Keep wallet state, pending items and dedu...\n- [session_summary] **Session summary: draftea_challenge**: ## Goal\nDocument the agreed six-month PostgreSQL and subsequent 54-month S3 Standard retention split, defer Glacier, update the cost estimate, and review secondary Region options with the user.\n## Instructions\nKeep ai/notes.md empty. No new ADR or gates, no Go proof until operations review and appro...\n- [session_summary] **Session summary: draftea_challenge**: ## Goal\nEvaluate costs and tradeoffs of a shorter PostgreSQL history with older financial records in S3.\n## Instructions\n- Exploratory review only. Keep the operations proposal and Go proof on hold pending user approval. Do not write to ai/notes.md.\n## Discoveries\n- At the draft's existing assumptio...\n- [discovery] **Estimate six-month Aurora plus S3 archive storage savings**: **What**: In the existing two-Region 1,576.8 GB/month history model (400 bets/s), a six-month Aurora I/O-Optimized window plus S3 Standard for the other 54 months costs ~$8,106/mo at month 60 vs $42,574/mo Aurora-only if all old bytes move. With only 80% of older bytes moving, ~$15,020/mo. Estimated...\n- [decision] **Adopt six hot months in PostgreSQL and 54 archived months in S3 Standard**: **What**: User explicitly accepted 6 months of PostgreSQL operational history plus the remaining 54 months of the original five-year period in S3 Standard. Defer Glacier as future work, update cost estimates, and review the secondary Region next. Do not assume a secondary Region is approved or start...\n- [session_summary] **Session summary: draftea_challenge**: ## Goal\nLog the user's accepted 28-day live-placement availability rule and present one consolidated operations proposal before Go validation.\n## Instructions\n- No more separate operational decision gates or additional ADRs. Pause for user review before starting the Go proof. Never write ai/notes.md...\n- [discovery] **Identify Aurora snapshot copy and retention cost risk**: **What**: AWS documents that Aurora DB cluster snapshot copies are full, not incremental; continuous automated in-region backups are a different mechanism.\n**Why**: Daily 10 TB cross-Region copies could introduce material transfer costs and stale recovery data. Must explicitly size the regional reco...\n- [architecture] **Reprice the operating proposal for six hot and 54 archived months**: **What**: Proposed primary AWS Fargate pools, Aurora PostgreSQL I/O-Optimized with failover reader, Valkey, MSK and SQS. Compared month 60 USD/month estimates: $22.3–25.3k primary only, $24.3–27.3k with S3 replication, $29–32k also with a storage-only Aurora Global Database secondary, $33.2–36.2k wi...\n- [discovery] **Quantify five-year PostgreSQL retention and unique key limits**: **What**: A 400 accepted bets/s planning assumption × 730 hours and 1.5 kB retained per bet including indexes gives 1.0512B bets and ~1.58 TB/month or ~94.6 TB over five years before extra headroom. Plan monthly history partitions with separate atomic business keys, not date-scoped dedupe.\n**Why**: ...\n\n\n---\nMemory stats: 123 sessions, 2033 observations across projects: draftea_challenge, be-frontend, be-backend, marbello, sponsor, scavenger-workspace, scavenger-hunt, eduzuniga, noemi-web, sponsorship_checklist, mono_cafe, fitness-challenge, notes-codex, /, peues-desplegar-a-vercel-que-necesitarias, calle_beat, calle beat, gatovolador 2, playwright, alfredo-app, realtime-voice-chat, referenced-chatgpt-conversation-this-is-an, fair_play_shield, memory_app, harness-eng-screening-02, dog_breed_app, vanillawebprojects, agentic_ai, date-app, final_project, downloads, assessment-cc-java-sr-01, reinforcement_learning, heymate-dashboard, computer_vision, 02_embeddings"}
> ```
>
> MCP tool call
>
> engram.mem_save
>
> ```json
> {
>   "title": "Adopt hybrid scaling and staged canary releases",
>   "type": "decision",
>   "topic_key": "operations/scaling-release",
>   "content": "**What**: User approved pre-scaling before matches plus demand-driven scaling with per-workload database budgets, and staged coordinated canaries with HTTP weights 5→25→100%, gradually increased worker counts, additive schema changes and safe code rollback. Begin the Go validation.\n**Why**: 60-second bursts can outpace reactive scaling. Limit exposure to bad releases without undoing committed money movements.\n**Where**: docs/operations.md, docs/architecture.md and specs/implementation.md.\n**Learned**: Sizing and deadlines are still hypotheses, not proven by the local Go tests."
> }
> ```
>
> ```text
> {"id":2034,"judgment_required":false,"project":"draftea_challenge","project_path":"/Users/eduzuniga/Development/draftea_challenge","project_source":"git_root","result":"Memory saved: \"Adopt hybrid scaling and staged canary releases\" (decision)","sync_id":"obs-b23152f17dc4ead0"}
> ```
>
> - Ran `pwd; ls -la; ls -la src; cat .gitignore; find . -name AGENTS.md; sed -n '25,66p' specs/implementation.md; sed -n '1,80p' docs/data-and-events.md; git status --short; cd src && go env GOMOD GOWORK GOOS GOARCH GOPATH GOPROXY CGO_ENABLED; ls "$(go env GOPATH)"/pkg/mod/github.com/jackc/ 2>/dev/null; ls /opt/homebrew/opt/postgresql@16/bin/{initdb,pg_ctl,psql,postgres} ; id -u; command -v gcc`
>
> - Ran `ls "$(go env GOPATH)"/pkg/mod/github.com/jackc/pgx; ls "$(go env GOPATH)"/pkg/mod/cache/download/github.com/jackc/pgx/v5/@v | head -40; cat src/go.mod; sed -n '4,14p;43,50p' docs/architecture.md; sed -n '9,16p;48,52p' docs/operations.md; wc -c ai/notes.md`
>
> - Ran `cat "$(go env GOPATH)/pkg/mod/github.com/jackc/pgx/v5@v5.12.0/go.mod" | head -32; cat docs/decisions/02*.md | head -20; sed -n '1,9p' docs/operations.md; cat specs/implementation.md | sed -n '130,143p'`
>
> - Wrote `./docs/architecture.md` (+3 -1)
> - Wrote `./docs/operations.md` (+5 -3)
> - Wrote `./specs/implementation.md` (+5 -4)
>
> - Ran `cat docs/decisions/03* | tail -10; ls "$(go env GOPATH)"/pkg/mod/golang.org/x | head -30; ls "$(go env GOPATH)"/pkg/mod/github.com/stretchr/`
>
> MCP tool call
>
> engram.mem_save
>
> ```json
> {
>   "title": "Use disposable PostgreSQL and observed lock waits for the Go proof",
>   "type": "architecture",
>   "topic_key": "validation/postgres-fixture",
>   "content": "**What**: Limit the proof to the accepted spend transaction (with a synthetic grant, no HTTP or external providers). Use pgx on independent connections to a temporary PostgreSQL cluster via a private local socket. Hold the first transaction uncommitted and observe the second via pg_blocking_pids instead of sleeps. Force a late database failure; reconcile ledger, replay and outbox records.\n**Why**: Retire the cross-process double-spend and replay risk with observable SQL contention, without provisioning AWS or touching an existing database.\n**Where**: src/ Go proof, specs/implementation.md.\n**Learned**: Count each expected fact once and keep declines generic, distinct from rollback/errors."
> }
> ```
>
> ```text
> {"id":2035,"judgment_required":false,"project":"draftea_challenge","project_path":"/Users/eduzuniga/Development/draftea_challenge","project_source":"git_root","result":"Memory saved: \"Use disposable PostgreSQL and observed lock waits for the Go proof\" (architecture)","sync_id":"obs-4dac29344583bbed"}
> ```
>
> - Ran ``cd src
> cat > schema.sql <<'SQL'
> -- Disposable proof schema, not a production migration.
> CREATE TABLE wallets (
>     owner_id text NOT NULL,
>     currency text NOT NULL,
>     status text NOT NULL DEFAULT 'ACTIVE',
>     available_minor bigint NOT NULL CHECK (available_minor >= 0),
>     wallet_seq bigint NOT NULL,
>     PRIMARY KEY (owner_id, currency)
> );
>
> CREATE TABLE market_gate (
>     market_id text PRIMARY KEY,
>     state text NOT NULL,
>     opening_version bigint NOT NULL
> );
>
> -- ID also identifies the resulting bet or withdrawal hold. Only the owning
> -- transaction sees a new claim before its terminal response is saved.
> CREATE TABLE requests (
>     id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
>     owner_id text NOT NULL,
>     operation text NOT NULL CHECK (operation IN ('stake', 'hold')),
>     request_key text NOT NULL,
>     terms jsonb NOT NULL,
>     accepted boolean,
>     UNIQUE (owner_id, operation, request_key)
> );
>
> CREATE TABLE bets (
>     id bigint PRIMARY KEY REFERENCES requests(id),
>     market_id text NOT NULL REFERENCES market_gate,
>     intent_id text NOT NULL UNIQUE,
>     reservation_id text NOT NULL UNIQUE,
>     admitted_at timestamptz NOT NULL
> );
>
> -- One row encodes both sides of a transfer in the same currency.
> -- The opening entry is the only transfer not caused by a spend request.
> CREATE TABLE transfers (
>     owner_id text NOT NULL,
>     currency text NOT NULL,
>     wallet_seq bigint NOT NULL,
>     request_id bigint UNIQUE REFERENCES requests(id),
>     debit text NOT NULL,
>     credit text NOT NULL,
>     amount_minor bigint NOT NULL CHECK (amount_minor > 0),
>     posted_at timestamptz NOT NULL DEFAULT clock_timestamp(),
>     PRIMARY KEY (owner_id, currency, wallet_seq),
>     FOREIGN KEY (owner_id, currency) REFERENCES wallets,
>     CHECK ((request_id IS NULL AND debit = 'clearing' AND credit = 'available')
>         OR (request_id IS NOT NULL AND debit = 'available' AND credit IN ('stakes', 'held')))
> );
>
> -- Only intent and identity are needed: no broker or serialized payload here.
> CREATE TABLE outbox (
>     request_id bigint REFERENCES requests(id),
>     fact text,
>     PRIMARY KEY (request_id, fact)
> );
>
> GRANT SELECT ON wallets, market_gate, requests TO poster;
> GRANT UPDATE (available_minor, wallet_seq) ON wallets TO poster;
> GRANT UPDATE (state) ON market_gate TO poster; -- required for FOR SHARE
> GRANT INSERT ON requests, bets, transfers, outbox TO poster;
> GRANT UPDATE (accepted) ON requests TO poster;
> SQL
> cat > spend.go <<'GO'
> // Package wallet models only the local, already-authorized spend boundary.
> package wallet
>
> import (
>     "context"
>     "errors"
>     "time"
>
>     "github.com/jackc/pgx/v5"
> )
>
> var (
>     ErrInvalid = errors.New("invalid spend")
>     ErrKeyReuse = errors.New("request key reused with different terms")
>     ErrAdmission = errors.New("market or reservation no longer valid")
> )
>
> // Grant is a synthetic verified reservation, not a client assertion.
> type Grant struct {
>     Reservation, Market, Selection string
>     Version, OddsMilli int64
>     Expires time.Time
> }
>
> // Owner comes from the authenticated principal. Intent IDs are globally unique.
> type Spend struct {
>     Owner, Operation, Key, Intent, Currency string
>     Minor int64
>     Grant Grant // absent for a withdrawal hold
> }
>
> type Result struct {
>     ID int64 // stable request ID; also bet or hold ID on acceptance
>     Accepted bool
> }
>
> func Execute(ctx context.Context, conn *pgx.Conn, s Spend) (Result, error) {
>     if s.Owner == "" || s.Key == "" || s.Intent == "" || s.Currency != "MXN" || s.Minor <= 0 {
>         return Result{}, ErrInvalid
>     }
>     g := s.Grant
>     switch s.Operation {
>     case "stake":
>         if g.Reservation == "" || g.Market == "" || g.Selection == "" || g.Version <= 0 || g.OddsMilli <= 1000 || g.Expires.IsZero() {
>             return Result{}, ErrInvalid
>         }
>     case "hold":
>         if g != (Grant{}) { return Result{}, ErrInvalid }
>     default:
>         return Result{}, ErrInvalid
>     }
>
>     var result Result
>     err := pgx.BeginTxFunc(ctx, conn, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
>         var err error
>         result, err = apply(ctx, tx, s)
>         return err
>     })
>     if err != nil {
>         // A lost COMMIT response is not a decline. Resolve with the same key.
>         return Result{}, err
>     }
>     return result, nil
> }
>
> // apply leaves commit to its caller. All SQL runs on the same connection.
> func apply(ctx context.Context, tx pgx.Tx, s Spend) (Result, error) {
>     var r Result
>     args := []any{s.Owner, s.Operation, s.Key, s}
>     err := tx.QueryRow(ctx, §INSERT INTO requests(owner_id,operation,request_key,terms)
>         VALUES ($1,$2,$3,$4) ON CONFLICT (owner_id,operation,request_key)
>         DO NOTHING RETURNING id§, args...).Scan(&r.ID)
>     if errors.Is(err, pgx.ErrNoRows) {
>         // A separate Read Committed statement sees the winning claim after a wait.
>         var same bool
>         err = tx.QueryRow(ctx, §SELECT id, accepted, terms = $4::jsonb FROM requests
>             WHERE owner_id=$1 AND operation=$2 AND request_key=$3§, args...).Scan(&r.ID, &r.Accepted, &same)
>         if err == nil && !same { return Result{}, ErrKeyReuse }
>         return r, err
>     }
>     if err != nil { return Result{}, err }
>
>     var seq int64
>     err = tx.QueryRow(ctx, §UPDATE wallets
>         SET available_minor=available_minor-$3, wallet_seq=wallet_seq+1
>         WHERE owner_id=$1 AND currency=$2 AND status='ACTIVE' AND available_minor >= $3 AND $3 > 0
>         RETURNING wallet_seq§, s.Owner, s.Currency, s.Minor).Scan(&seq)
>     switch {
>     case err == nil:
>         if err = post(ctx, tx, s, r.ID, seq); err != nil { return Result{}, err }
>         r.Accepted = true
>     case errors.Is(err, pgx.ErrNoRows):
>         // Save the generic decline, not a guessed reason.
>     default:
>         return Result{}, err
>     }
>     _, err = tx.Exec(ctx, §UPDATE requests SET accepted=$2 WHERE id=$1§, r.ID, r.Accepted)
>     return r, err
> }
>
> func post(ctx context.Context, tx pgx.Tx, s Spend, id, seq int64) error {
>     credit := "held"
>     facts := []string{"WalletPostingRecorded", "WalletBalanceChanged", "WalletRefreshRequested"}
>     if s.Operation == "stake" {
>         g := s.Grant
>         var open bool
>         err := tx.QueryRow(ctx, §SELECT state='OPEN' AND opening_version=$2
>             FROM market_gate WHERE market_id=$1 FOR SHARE§, g.Market, g.Version).Scan(&open)
>         if errors.Is(err, pgx.ErrNoRows) || (err == nil && !open) { return ErrAdmission }
>         if err != nil { return err }
>         // Sample database time after both wallet and market lock waits.
>         var at time.Time
>         if err = tx.QueryRow(ctx, "SELECT clock_timestamp()").Scan(&at); err != nil { return err }
>         if !at.Before(g.Expires) { return ErrAdmission }
>         _, err = tx.Exec(ctx, §INSERT INTO bets(id,market_id,intent_id,reservation_id,admitted_at)
>             VALUES ($1,$2,$3,$4,$5)§, id, g.Market, s.Intent, g.Reservation, at)
>         if err != nil { return err }
>         credit = "stakes"
>         facts = append(facts, "BetAccepted")
>     }
>
>     _, err := tx.Exec(ctx, §INSERT INTO transfers(owner_id,currency,wallet_seq,request_id,debit,credit,amount_minor)
>         VALUES ($1,$2,$3,$4,'available',$5,$6)§, s.Owner, s.Currency, seq, id, credit, s.Minor)
>     if err != nil { return err }
>     _, err = tx.Exec(ctx, §INSERT INTO outbox(request_id,fact) SELECT $1, unnest($2::text[])§, id, facts)
>     return err
> }
> GO
> sed -i '' 's/§/`/g' spend.go
> gofmt -w spend.go
> go mod edit -require=github.com/jackc/pgx/v5@v5.12.0
> go mod tidy && go mod verify; cat go.mod``
>
> MCP tool call
>
> engram.mem_save
>
> ```json
> {
>   "title": "Pin pgx for the PostgreSQL spend proof",
>   "type": "config",
>   "topic_key": "validation/go-driver",
>   "content": "**What**: Added github.com/jackc/pgx/v5 v5.12.0 and verified dependencies in the existing Go 1.25 module.\n**Why**: Real separate PostgreSQL connections and explicit Read Committed transactions are needed to exercise cross-session locks.\n**Where**: src/go.mod, src/go.sum.\n**Learned**: Local Go module cache already included the compatible driver; no database server configuration is required outside the disposable test harness."
> }
> ```
>
> ```text
> {"id":2036,"judgment_required":false,"project":"draftea_challenge","project_path":"/Users/eduzuniga/Development/draftea_challenge","project_source":"git_root","result":"Memory saved: \"Pin pgx for the PostgreSQL spend proof\" (config)","sync_id":"obs-c7e23fc64e16d4bf"}
> ```
>
> </details>
</details>

> Before the go test, I would like you to plan briefly and give me a single list with the validation, what to test, what to expect, in simple terms. We qwill continue the impl in another session

I've logged the scaling and deployment decisions. Implementation is paused, and **no Go tests have been written or executed yet.**

## Go validation plan

We will use Go and a real disposable PostgreSQL database.

| # | What to test | Expected result |
|---|---|---|
| 1 | Two simultaneous $80 bets with a $100 balance | Only one succeeds. Balance: $20. |
| 2 | Two simultaneous $40 bets with a $100 balance | Both succeed. Balance: $20. |
| 3 | Simultaneous $80 bet and $80 withdrawal | Only one succeeds. No overspending. |
| 4 | Same bet submitted multiple times concurrently | One bet, one debit, same response. |
| 5 | Successful bet followed by a client timeout and retry | Original bet returned without another debit. |
| 6 | Same request ID reused with a different amount | Request rejected without changing the balance. |
| 7 | Database failure halfway through placement | Everything rolls back. No partial financial records. |
| 8 | Retry after a failed transaction | Transaction succeeds exactly once. |
| 9 | Two different users placing bets simultaneously | One user's wallet lock does not block the other. |
| 10 | Market closes while a bet is processing | Only bets admitted before closure succeed. |
| 11 | Odds authorization expires while processing | Bet rejected and provisional debit rolled back. |
| 12 | Invalid amount, currency or account | No financial changes. |
| 13 | Rebuild the balance from ledger entries | Reconstructed balance matches the stored balance. |
| 14 | Verify financial events after success, failure and retries | Each expected event is recorded once, with none from rolled-back transactions. |

## Key Learnings:

1. Our priority is proving financial correctness under concurrency, retries and failures.
2. Production throughput, AWS infrastructure and full settlement implementation remain outside this thin validation scope.

We'll resume implementation next session.
