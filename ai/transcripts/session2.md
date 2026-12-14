# Run PostgreSQL validation tests

> Let's resume the Go validation where we left off. Please implement and run the 14 test cases we discussed using PostgreSQL and let's review the results together. We can help our self with docker for the bd instance

<details><summary>2 previous messages</summary>

> I found the exact 14 cases from our last session. I’ll use a disposable PostgreSQL 16 container and separate database connections so we can verify which transactions actually wait, then run all 14 cases ten times with Go’s race detector.
>
> The first run passed all 140 executions. PostgreSQL showed the second spend waiting on the same wallet while a different wallet could commit. I’ll tighten the expiry and cleanup checks, then rerun the suite so the results reflect the final code.
</details>

**All 14 test cases passed.** We ran each case 10 times against a real PostgreSQL database in Docker, with Go's race detector enabled.

| Metric | Result |
|---|---|
| PostgreSQL | 16.11 |
| Go | 1.25.6 |
| Test executions | 140 |
| Passed | 140 ✅ |
| Failed | 0 |
| Data races detected | 0 |
| Execution time | 32.82 seconds |

## Results review

All monetary amounts are in MXN.

| # | Test case | Observed result | Status |
|---|---|---|---|
| 1 | Two simultaneous $80 bets against $100 | One accepted. $20 remaining. | ✅ |
| 2 | Two simultaneous $40 bets against $100 | Both accepted. $20 remaining. | ✅ |
| 3 | $80 bet vs. $80 withdrawal | Only one succeeded, regardless of which went first. | ✅ |
| 4 | Concurrent duplicate bets | Same bet ID, one debit. | ✅ |
| 5 | Client timeout and retry | Original bet returned, even after market closure and authorization expiry. | ✅ |
| 6 | Same request key, different amount | Rejected without another debit. | ✅ |
| 7 | Database failure during placement | Everything rolled back. | ✅ |
| 8 | Retry after transaction failure | Succeeded exactly once. | ✅ |
| 9 | Different users betting simultaneously | Wallet B committed while wallet A was locked. | ✅ |
| 10 | Market closes during placement | Only admitted and committed bets survived. | ✅ |
| 11 | Odds authorization expires during processing | Bet rejected and debit rolled back. | ✅ |
| 12 | Invalid amount, currency or account | No financial changes. | ✅ |
| 13 | Rebuild balance from ledger | $45 available + $40 staked + $15 held = $100. | ✅ |
| 14 | Financial events after success, failure and retries | Each expected event recorded exactly once. | ✅ |

## What I find most interesting

**Test 9 — Lock granularity.** We directly observed PostgreSQL's lock waits rather than assuming concurrency from execution timing.

- User A's first transaction remained uncommitted.
- User A's second transaction waited.
- User B successfully placed a bet on the same market.
- When A's first transaction committed, the second was declined.
- When we repeated the scenario with a rollback, the second succeeded.

This provides strong evidence for our decision to use conditional updates at Read Committed isolation.

**Test 10 — Market closure.** We forced both execution orders. When placement obtained the shared market lock first, closure waited. When closure obtained the lock first, placement was rejected. The subsequent settlement scan included only committed bets.

**Test 7 — Atomicity.** We deliberately injected a database error after writing the bet, transfer and outbox records, but before saving the final response. Nothing survived the rollback, including the idempotency key.

## Implementation

- [Test cases](src/spend_test.go)
- [PostgreSQL fixtures and concurrency helpers](src/fixture_test.go)
- [Docker test runner](src/test.sh)
- [Documented results and limitations](src/README.md)

To reproduce everything from the repository root:

```bash
./src/test.sh -v
```

The script creates and removes its own PostgreSQL container. No existing databases are modified.

## Key Learnings:

1. Our existing transaction implementation passed without requiring changes.
2. PostgreSQL correctly serialized conflicting wallet writes without blocking unrelated wallets in the tested scenarios.
3. Idempotency, rollback and ledger reconciliation behaved as designed.
4. **Correctness is validated for these scenarios, not production scalability.** We have not demonstrated 12,000 placements per second, actual provider guarantees, broker delivery or full settlement performance.

I'd suggest we review whether this evidence is sufficient for the challenge before expanding the implementation. My recommendation is to keep the Go proof focused on these 14 cases.

> I agree, let's keep the Go proof focused on these 14 cases. What's left to complete the challenge?

We're in the final stretch. **The technical design and Go validation are complete.** What remains is primarily documentation, review and submission preparation.

I checked the repository against the original challenge requirements.

## 1. Current status

| Deliverable | Status |
|---|---|
| Assumptions and open questions | ✅ Complete |
| Architecture and technology decisions | ✅ Complete |
| Data model and event contracts | ✅ Complete |
| Infrastructure, scaling and cost estimates | ✅ Complete |
| Architecture decision records (8/8) | ✅ Complete |
| Implementation specs and AI prompts | ✅ Complete |
| Go validation (14/14 cases) | ✅ Complete |
| Architecture diagrams | 🟡 Final review |
| Root README | 🔴 Pending |
| AI collaboration notes | 🔴 Pending |
| AI conversation exports | 🔴 Pending |
| Final submission review | 🔴 Pending |
| Git repository delivery | 🔴 Pending |

## 2. Remaining work

### Step 1 — Finalize architecture diagrams

We currently have four Mermaid diagrams. I recommend separating the existing combined diagram into two distinct views to match the brief explicitly.

- System context diagram.
- Container diagram.
- Bet placement sequence.
- Settlement sequence.
- Failure and recovery sequence.

We should render and review all five together.

### Step 2 — Write the README

The challenge requires **exactly one page** covering:

- Our approach.
- The five most important decisions.
- The three biggest risks.
- What we would do next.
- A reference to our Go validation and results.

This is particularly important because it's the first impression of our submission.

### Step 3 — Complete the AI collaboration evidence

AI collaboration accounts for **15% of the evaluation**.

- **`ai/notes.md`** — You write this personally, as previously agreed. Explain where AI was wrong or shallow, what you challenged, what you overrode and what you verified.
- **`ai/transcripts/`** — Export every conversation used during the challenge, complete and unedited, including dead ends and disagreements.

### Step 4 — Final technical review

I recommend reviewing the entire submission as if we were the Draftea interviewers.

- Verify explicit answers to all nine challenge questions.
- Check consistency across documents and decisions.
- Challenge our assumptions and identify weak arguments.
- Distinguish measured results from estimates.
- Validate cost and capacity calculations.
- Remove unnecessary complexity and repetition.
- Verify all hard page limits after rendering.

### Step 5 — Package and submit

- Validate links and diagrams.
- Review repository contents for sensitive information.
- Run the submission checklist.
- Create the Git commit and prepare the repository for delivery.

The repository is initialized but currently has no commits or configured remote.

## 3. Prepare for the live interview

After submission, we should simulate the 60-minute defense described in the brief:

- Architecture walkthrough.
- Deep dive into two decisions.
- Unexpected requirement change.
- Production incident investigation.

## Key Learnings:

1. No additional implementation is necessary. The challenge explicitly states that a full implementation earns no extra credit.
2. Our remaining opportunity is improving communication, demonstrating engineering judgment and making the design easy to defend.

**My recommendation is to start with Step 1: finalize the five architecture diagrams together.** Then we'll write the README based on the completed design and finish with a critical review of the entire submission.

> lets go with step 1

<details><summary>2 previous messages</summary>

> I’ll split the context and container views, check the three sequences against the design and Go results, then render all five and verify the six-page limit on both Letter and A4.
>
> All five diagrams render. The first print check ran to eight pages, so I shortened labels and removed repeated text. Both previews now fit six pages. I also corrected the placement sequence: a wallet decline is saved for replay, while a failed market check rolls back the debit and request key.
</details>

**Step 1 is complete.** All five diagrams are now in [architecture.md](./docs/architecture.md), using Mermaid.

I've also rendered the complete document and verified that it fits the **six-page limit** on both Letter and A4.

[Review the complete architecture PDF](~/.codex/visualizations/2026/12/14/01a275af-9530-7d92-a781-e387c6866161/Architecture-Letter.pdf)

## 1. System context

Shows what our system owns, its external dependencies and the teams consuming its events.

![System context](~/.codex/visualizations/2026/12/14/01a275af-9530-7d92-a781-e387c6866161/01-context.png)

## 2. Containers

Shows our three independently scalable Go services, shared PostgreSQL writer, cache, messaging infrastructure and financial archive.

![Containers](~/.codex/visualizations/2026/12/14/01a275af-9530-7d92-a781-e387c6866161/02-containers.png)

## 3. Bet placement

Shows odds reservation, conditional debit, market admission and transaction boundaries.

![Bet placement](~/.codex/visualizations/2026/12/14/01a275af-9530-7d92-a781-e387c6866161/03-placement.png)

## 4. Market settlement

Shows result ingestion, job distribution, transactional batches and the separation between recording winnings and making them spendable.

![Market settlement](~/.codex/visualizations/2026/12/14/01a275af-9530-7d92-a781-e387c6866161/04-settlement.png)

## 5. Failure and recovery

Shows what happens when a worker crashes after settling 1,000 bets. Its replacement resumes from PostgreSQL's committed checkpoint rather than starting over.

![Worker recovery](~/.codex/visualizations/2026/12/14/01a275af-9530-7d92-a781-e387c6866161/05-recovery.png)

## Key Learnings:

1. Separating context and containers makes our external dependencies and internal architecture easier to explain.
2. The placement diagram now correctly distinguishes a stored wallet decline from a transaction rollback, matching our Go validation.
3. The recovery diagram makes our central settlement decision explicit: **SQS distributes work; PostgreSQL determines financial progress.**

I'd like us to review these five diagrams together before moving on to Step 2, the README.

> why you created a pdf, the deliverable it's a md

You're right. **The deliverable is Markdown, not PDF.**

I generated the PDFs only to verify the six-page limit and check diagram readability. They are outside the repository and won't be part of the submission.

The actual deliverable is [docs/architecture.md](./docs/architecture.md), with all five diagrams embedded in Mermaid.

## Key Learnings:
1. We'll keep all deliverables and future reviews in Markdown.

> Let's move on to step 2, let's write the README.md and review it together.

<details><summary>1 previous message</summary>

> I’ll draft the root README in Markdown, link the five decisions to their supporting docs, and check the one-page fit without creating a PDF. I’ll keep the measured Go results separate from the production targets.
</details>

I've written the [README.md](./README.md). It fits within one page in both Letter and A4 layouts, and all nine links have been validated.

Let's review the content together.

---

# Draftea · Wallet and bet settlement

An accepted bet and its debit must commit together, even if the client never gets the reply. For a team of six, I’d ship one Go application and scale the API, settlement workers and event publisher separately. They share one Aurora PostgreSQL writer so accepting a bet needs no distributed transaction.

## Five decisions

1. **Spend from the wallet row, audit from the ledger.** Bets and withdrawal holds use the same conditional debit. Commit the bet or hold, balanced transfer, response and outbox together. An identical retry returns the saved response. A changed amount under the same key is rejected.

2. **Reserve odds before locking funds.** Ask for confirmation if the price moves outside the approved range. After locking the wallet and taking a shared market lock, check that the same market version is open and the grant is still valid. Closure waits for admitted bets to commit or roll back.

3. **Resume settlement from PostgreSQL.** SQS carries job IDs, not payment instructions. Workers commit up to 50 outcomes with their financial effects and cursor. After a crash, the next worker resumes from the last committed key.

4. **Keep winnings pending until confirmed.** Release only after the waiting period and confirmation of the active result revision. A correction after payout opens a review rather than silently debiting the customer.

5. **Publish committed facts at least once.** The publisher retries from the outbox. Each team can replay Kafka independently and must deduplicate by event ID. Ordering applies per bet or wallet, not globally.

## Three biggest risks

- **Writer saturation.** A burst of 12,000 bets/s can overlap a 500,000-bet settlement. Allowing five seconds for dispatch leaves 55 seconds to commit 475,000 outcomes, or at least 8,637/s, on the same writer.
- **Provider guarantees.** If an odds grant can be revoked before expiry, the local market check cannot guarantee acceptance at the reserved price.
- **Delayed or corrected results.** Waiting protects against early corrections but delays spendable credit. A late reversal after withdrawal can still leave Draftea with a loss.

## Evidence and next steps

The Go proof passed all 14 cases ten times on PostgreSQL 16.11 with the race detector. Two concurrent MXN 80 bets against MXN 100 left MXN 20 and one bet. Run `./src/test.sh -v` with Docker. This tests local correctness, not throughput.

Next, confirm the provider and payout assumptions, especially whether pending wins count as settled. Then test the combined load with a worker crash. Target placement p99 below 400 ms, 95% of outcomes committed within 60 seconds and all within five minutes. Measure time to spendable credit separately.

---

## My review

I deliberately prioritized financial correctness and recovery over infrastructure details. The architecture and operations documents already explain our technology choices.

There are two points I'd like us to discuss:

- **Decision 5:** Should we keep event delivery among the five most important decisions, or replace it with our security strategy for financial operations?
- **Risk 3:** Should we keep late result corrections, or prioritize regional disaster recovery and potentially unrecoverable financial history?

My recommendation is to keep both as written because they directly address the challenge's core business problems.

## Key Learnings:

1. The README should communicate our engineering judgment rather than summarize every document.
2. Our executable proof gives us concrete evidence without overstating production readiness.

**What do you think about the five decisions and three risks we selected?**

> please go deep in the 2 pending points, not clear for me

Let me explain both points using real business scenarios, the alternatives we considered, and why I brought them up for discussion.

First, **we aren't deciding whether to implement these protections.** All four are already part of our design. We're deciding which ones deserve to be highlighted on the first page of our submission, given Draftea's limit of five decisions and three risks.

# 1. Decision 5 — Event delivery vs. financial security

## Option A — Reliable event delivery (current README)

Imagine a user places a $100 bet.

Our system successfully:
- Deducts $100 from the wallet.
- Registers the bet.
- Commits the transaction.

Immediately afterward, the application crashes before notifying the other teams.

What happens?

| Team | Potential consequence |
|---|---|
| Notifications | The customer never receives confirmation. |
| Bonuses | The customer doesn't receive an eligible promotion. |
| Risk | Suspicious betting activity goes undetected. |
| Analytics | Business metrics become inaccurate. |
| Regulatory reporting | A financial operation could be missing from a report. |

The financial transaction succeeded, but the rest of the organization doesn't know about it.

### Our solution: Transactional Outbox + Kafka

We save the financial operation and the intention to publish its events inside the same PostgreSQL transaction.

```text
PostgreSQL transaction
├── Update wallet balance
├── Register bet
├── Record ledger transfer
├── Save request response
└── Save outgoing events
          │
        COMMIT
          │
          ▼
    Event publisher
          │
          ▼
        Kafka
          │
          ├── Notifications
          ├── Bonuses
          ├── Risk
          ├── Analytics
          └── Regulatory reporting
```

If the application crashes after committing, another publisher can recover the pending events.

However, there's another problem: what if Kafka receives the event, but the publisher crashes before recording that it succeeded?

The event could be delivered twice.

That's why we selected **at-least-once delivery with idempotent consumers**, rather than promising exactly-once delivery across independent systems.

Each consumer must recognize previously processed event IDs and avoid repeating the business effect.

### Why this decision matters

It demonstrates that we understand distributed systems beyond simply selecting Kafka.

We've addressed:

- Lost events.
- Duplicate delivery.
- Consumer outages.
- Independent replay.
- Event ordering.
- Schema evolution.
- Separation between financial transactions and downstream processing.

The tradeoff is additional infrastructure, operational complexity and consumer responsibilities.

[Review ADR 07 — Event delivery](./docs/decisions/07-event-delivery.md)

---

## Option B — Financial security

Now imagine a different scenario.

A customer's authenticated session is stolen. An unauthorized person attempts to withdraw $10,000 from the customer's wallet.

From a purely transactional perspective, everything could be valid:

- The account exists.
- The balance is sufficient.
- The request ID is unique.
- The transaction is correctly committed.
- The ledger is perfectly balanced.

**We could execute a fraudulent withdrawal with perfect financial consistency.**

That's the distinction between financial correctness and financial authorization.

### Our solution: Layered authorization

We designed several independent protections.

| Operation | Required protection |
|---|---|
| Access from a new device | Device enrollment and identity verification |
| Mobile bet | Trusted device and approval bound to the transaction |
| Web bet | Trusted device and fresh reauthentication |
| Regular withdrawal | Fresh reauthentication on every withdrawal |
| High-value withdrawal | Reauthentication, face matching and liveness |
| Suspicious withdrawal | Reauthentication, face matching and liveness |
| Change payout destination | Additional identity verification |
| Account recovery | Additional identity verification |
| Sensitive administrative action | Independent approval and restricted permissions |

We also decided against requiring facial verification for every withdrawal.

Why? Because an outage in the facial verification provider would prevent every customer from withdrawing money, including routine, low-risk withdrawals.

Instead, we require fresh reauthentication for every withdrawal and apply additional verification according to risk.

### Why this decision matters

It demonstrates that we understand:

- Account takeover and fraud.
- The difference between authentication and transaction authorization.
- Provider dependency risks.
- Customer experience versus security.
- Internal threats and privileged access.
- Protection of sensitive customer information.

[Review ADR 08 — Financial security](./docs/decisions/08-withdrawal-security.md)

---

## Comparing both options

| Criterion | A. Event delivery | B. Financial security |
|---|---|---|
| Protects financial consistency across systems | High | Indirectly |
| Protects against unauthorized transactions | Indirectly | High |
| Explicitly requested in the challenge | Yes | Partially |
| Demonstrates distributed systems knowledge | High | Medium |
| Demonstrates production and business awareness | High | High |
| Differentiates us from a generic AI solution | Medium | High |
| Already supported by executable evidence | Partially — outbox creation | No |

### My recommendation

After looking at both more deeply, I think **security deserves more visibility than our current README gives it**, especially because you personally challenged the initial security approach and helped shape the stronger proposal.

However, event delivery is explicitly one of Draftea's nine mandatory questions.

I would therefore recommend a third option:

**Keep event delivery as Decision 5, but incorporate financial authorization into Decision 1.**

For example:

> **Authorize every spend and commit it atomically.** Require trusted devices and transaction-bound approval, with additional verification for sensitive withdrawals. Bets and withdrawal holds share one conditional debit. Record the financial operation, ledger transfer, response and outgoing events in one transaction.

This gives both topics visibility without exceeding five decisions.

---

# 2. Risk 3 — Late result corrections vs. regional disaster recovery

This is a different discussion. Here we're comparing two situations where the company could suffer financial losses even when the system behaves exactly as designed.

## Option A — Late result corrections (current README)

Imagine the following scenario.

A customer bets $100 at decimal odds of 2.00.

| Time | Action | Available balance | Pending winnings |
|---|---|---:|---:|
| 10:00 | Initial balance | $100 | $0 |
| 10:01 | Customer places bet | $0 | $0 |
| 12:00 | Provider declares a win | $0 | $200 |
| 12:05 | Waiting period and confirmation completed | $200 | $0 |
| 12:06 | Customer withdraws winnings | $0 | $0 |
| 12:30 | Provider corrects result to a loss | $0 | $0 |

The times are illustrative.

The customer has already withdrawn $200, but the provider now says the bet was lost.

**Who absorbs the $200?**

We cannot simply:

- Reverse a completed external withdrawal.
- Delete the original winning transaction.
- Assume the customer owes us money.
- Assume the provider will reimburse us.
- Automatically deduct money from future deposits.

Those actions require business, contractual and potentially legal decisions.

### Our solution

We designed a two-stage settlement process:

```text
Winning result received
          │
          ▼
    Pending winnings
          │
          ├── Correction received → Recalculate entitlement
          │
          ▼
 Waiting period completed
          +
 Provider confirmation
          │
          ▼
    Available balance
          │
          ▼
    Possible withdrawal
```

If a correction arrives before release, we can adjust the pending amount through linked ledger entries.

If it arrives after release, we preserve the financial history and open an exception for investigation and reconciliation.

### The remaining risk

A waiting period reduces exposure but cannot eliminate it.

There's also a direct conflict with the challenge:

> 95% of a market's bets must be settled within 60 seconds, and all within five minutes.

What does **settled** mean?

- The result has been calculated and recorded?
- Or the customer can already spend the winnings?

Our current design assumes the first interpretation.

If Draftea requires the second, our waiting period and provider confirmation dependency could violate the SLA.

That is why this is an important business and technical risk.

[Review ADR 05 — Corrections](./docs/decisions/05-corrections.md)

---

## Option B — Regional disaster recovery

This is the extreme scenario we previously discussed and agreed to defer beyond the challenge.

Imagine a customer has $100 available and places an $80 bet.

```text
Primary AWS Region                 Secondary AWS Region
──────────────────                 ────────────────────
Balance: $100                      Balance: $100
       │
       ▼
Accept $80 bet
       │
       ▼
Commit transaction
Balance: $20
       │
       ▼
Customer receives confirmation
       │
       ▼
Replication still pending ────────► Balance: $100
       │
       ▼
Primary Region permanently lost
```

The secondary Region still believes the customer has $100 because it never received the latest transaction.

If we immediately resume operations there, the customer could spend the same money again.

Even worse, we may have lost the record of their accepted bet.

### Our solution

We selected Option C for regional recovery:

- Aurora storage replication to a secondary Region.
- Independent S3 archive replication.
- No permanently running secondary application fleet.
- No automatic promotion.
- Stop financial operations when transaction history cannot be verified.
- Reconcile and verify financial records before reopening.

This reduces infrastructure costs while prioritizing financial correctness over availability.

### The remaining risk

If the primary Region is permanently destroyed before replication completes, **we cannot guarantee recovery of every acknowledged transaction**.

Stopping operations prevents further incorrect financial activity, but it does not reconstruct information that no longer exists.

We would need a stronger cross-Region durability mechanism to address that guarantee, introducing additional latency, availability tradeoffs, complexity and cost.

As you previously decided, we are not solving that scenario within this challenge.

[Review regional recovery strategy](./docs/operations.md#failure-and-recovery)

---

## Comparing both risks

| Criterion | A. Late corrections | B. Permanent regional loss |
|---|---|---|
| Expected frequency | Recurring possibility | Exceptional scenario |
| Potential impact | Individual bets or entire markets | Potentially platform-wide |
| Can cause financial losses | Yes | Yes |
| Explicitly mentioned in the challenge | Yes | Not directly |
| Creates a business-policy conflict | Yes | Yes |
| Creates an SLA conflict | Yes | Yes |
| Fully solved by our design | No | No |
| Primary mitigation | Pending winnings and confirmation | Replication and stopping operations |
| Requires further investment | Provider agreements and risk policy | Additional infrastructure and durability guarantees |

### My recommendation

I would keep **late result corrections as Risk 3**.

The reason isn't that permanent regional loss is less serious. Its potential impact is considerably larger.

The reason is that late corrections are part of the expected business behavior described by Draftea, while permanent destruction of a Region is an exceptional scenario that we explicitly documented and deferred.

However, I would also make our financial recovery principle visible in the README's opening paragraph:

> When financial history cannot be verified, we stop money movement rather than risk spending or paying twice.

This communicates our priorities without reopening the disaster recovery design.

---

# 3. My proposed final selection

Taking everything into account, I would organize the README as follows:

### Five decisions

| # | Decision | What it protects |
|---|---|---|
| 1 | Secure authorization and atomic financial transactions | Unauthorized spending, double spending and duplicate requests |
| 2 | Reserve odds before locking funds | Incorrect prices and late bet acceptance |
| 3 | Resumable settlement through PostgreSQL | Interrupted settlements and duplicate payouts |
| 4 | Pending winnings until confirmation | Premature payouts and corrections |
| 5 | Transactional outbox and idempotent event delivery | Missing events and duplicate downstream effects |

### Three biggest risks

| # | Risk | Main concern |
|---|---|---|
| 1 | Shared PostgreSQL writer saturation | Placement and settlement competing for capacity |
| 2 | External provider guarantees | Availability and validity of odds and payment confirmations |
| 3 | Delayed or corrected results | Settlement SLA and financial exposure after payout |

Additionally, the introduction would explicitly state that we prioritize financial correctness over availability during uncertain recovery.

## Key Learnings:

1. **Financial correctness and financial authorization are different problems.** A perfectly consistent transaction can still be fraudulent.
2. **Pending winnings reduce correction risk but cannot eliminate financial exposure.**
3. **Disaster recovery and zero data loss are different guarantees.** Replication alone does not necessarily provide both.
4. We can highlight our security and recovery principles without removing either of the original README topics.

**My proposal is to make those two small improvements to the README rather than replace Decision 5 or Risk 3.** I haven't modified the document yet. Let's agree on the direction first.

> I agree, let's make those two improvements to the README.md and review the final version

<details><summary>1 previous message</summary>

> <details><summary>Edited a file, ran 3 commands</summary>
>
> - Ran `cat README.md; ls -d /tmp/draftea-diagrams.zuVkJL/node_modules/puppeteer-core; head -12 docs/decisions/08-withdrawal-security.md`
> - Wrote `./README.md` (+4 -2)
> - Ran `cd /Users/eduzuniga/Development/draftea_challenge
> wc -w README.md
> NODE_PATH=/tmp/draftea-diagrams.zuVkJL/node_modules node <<'JS'
> const {execFileSync}=require('child_process'), fs=require('fs'),puppeteer=require('puppeteer-core')
> const md=path=>execFileSync("pandoc",['-f','gfm','-t','html','--wrap=none',path],{encoding:'utf8'})
> const html=md('README.md')
> for(const [,href] of html.matchAll(/href="([^"]+)"/g)){
> const [path,id]=href.split('#')
> if(!fs.existsSync(path)||id&&!md(path).includes('id="'+id+'"'))throw Error(href)
> }
> ;(async()=>{
> const b=await puppeteer.launch({executablePath:'/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'})
> try{const p=await b.newPage()
> await p.setContent('<style>body{margin:0;font:11pt/1.35 Arial}h1,h2{line-height:1.16;margin:12pt 0 6pt}h1{font-size:22pt;margin-top:0}h2{font-size:15pt}p,ul,ol{margin:0 0 7pt}li{margin-bottom:4pt}ol,ul{padding-left:22pt}code{font-size:10pt}</style><main>'+html+'</main>')
> console.log('decisions, risks, links:',await p.evaluate(()=>['ol li','ul li','a'].map(sel=>document.querySelectorAll(sel).length)))
> for(const [format,width,height] of [['Letter',691,931],['A4',668,997]]){
> await p.setViewport({width,height})
> console.log(format,'available height',height,'used',await p.evaluate(()=>document.querySelector('main').offsetHeight))
> }
> }finally{await b.close()}
> })()
> JS
> cat README.md`
> - Wrote `./README.md` (+1 -1)
> - Ran `cd /Users/eduzuniga/Development/draftea_challenge
> wc -w README.md
> NODE_PATH=/tmp/draftea-diagrams.zuVkJL/node_modules node <<'JS'
> const {execFileSync}=require('child_process'), fs=require('fs'),puppeteer=require('puppeteer-core')
> const md=path=>execFileSync("pandoc",['-f','gfm','-t','html','--wrap=none',path],{encoding:'utf8'})
> const html=md('README.md')
> for(const [,href] of html.matchAll(/href="([^"]+)"/g)){
> const [path,id]=href.split('#')
> if(!fs.existsSync(path)||id&&!md(path).includes('id="'+id+'"'))throw Error(href)
> }
> ;(async()=>{
> const b=await puppeteer.launch({executablePath:'/Applications/Google Chrome.app/Contents/MacOS/Google Chrome'})
> try{const p=await b.newPage()
> await p.setContent('<style>body{margin:0;font:11pt/1.35 Arial}h1,h2{line-height:1.16;margin:12pt 0 6pt}h1{font-size:22pt;margin-top:0}h2{font-size:15pt}p,ul,ol{margin:0 0 7pt}li{margin-bottom:4pt}ol,ul{padding-left:22pt}code{font-size:10pt}</style><main>'+html+'</main>')
> console.log('decisions, risks, links:',await p.evaluate(()=>['ol li','ul li','a'].map(sel=>document.querySelectorAll(sel).length)))
> for(const [format,width,height] of [['Letter',691,931],['A4',668,997]]){
> await p.setViewport({width,height})
> console.log(format,'available height',height,'used',await p.evaluate(()=>document.querySelector('main').offsetHeight))
> }
> }finally{await b.close()}
> })()
> JS`
> - Wrote `./README.md` (+1 -1)
>
> </details>
</details>

I've applied both improvements to the [README.md](./README.md).

- ✅ Financial security incorporated into Decision 1.
- ✅ Financial recovery principle incorporated into the introduction.
- ✅ Five decisions and three risks preserved.
- ✅ All 11 internal links validated.
- ✅ Fits within one page on both Letter and A4 layouts.

Here is the final version for our review.

---

# Draftea · Wallet and bet settlement

An accepted bet and its debit must commit together, even if the client never gets the reply. If we cannot verify financial history, **we stop moving money rather than risk a second debit or payout.**

For a team of six, I’d ship one Go application and scale the API, settlement workers and event publisher separately. They share one Aurora PostgreSQL writer so accepting a bet needs no distributed transaction.

## Five decisions

1. **Authorize each spend and commit it atomically.** Require a trusted device and approval tied to the exact transaction. Add face matching and liveness checks for suspicious or high-value withdrawals. Bets and withdrawal holds share one conditional debit. Commit the bet or hold, balanced ledger transfer, response and outbox together. Return the saved response on retry; reject changed terms under the same key.

2. **Reserve odds before locking funds.** Ask for confirmation if the price moves outside the approved range. After locking the wallet and taking a shared market lock, check that the same market version is open and the grant is still valid. Closure waits for admitted bets to commit or roll back.

3. **Resume settlement from PostgreSQL.** SQS carries job IDs, not payment instructions. Workers commit up to 50 outcomes with their financial effects and cursor. After a crash, the next worker resumes from the last committed key.

4. **Keep winnings pending until confirmed.** Release only after the waiting period and confirmation of the active result revision. A correction after payout opens a review rather than silently debiting the customer.

5. **Publish committed facts at least once.** The publisher retries from the outbox. Each team can replay Kafka independently and must deduplicate by event ID. Ordering applies per bet or wallet, not globally.

## Three biggest risks

- **Writer saturation.** A burst of 12,000 bets/s can overlap a 500,000-bet settlement. Allowing five seconds for dispatch leaves 55 seconds to commit 475,000 outcomes, or at least 8,637/s, on the same writer.
- **Provider guarantees.** If an odds grant can be revoked before expiry, the local market check cannot guarantee acceptance at the reserved price.
- **Delayed or corrected results.** Waiting protects against early corrections but delays spendable credit. A late reversal after withdrawal can still leave Draftea with a loss.

## Evidence and next steps

The Go proof passed all 14 cases ten times on PostgreSQL 16.11 with the race detector. Two concurrent MXN 80 bets against MXN 100 left MXN 20 and one bet. Run `./src/test.sh -v` with Docker. This tests local correctness, not throughput.

Next, confirm the provider and payout assumptions, especially whether pending wins count as settled. Then test the combined load with a worker crash. Target placement p99 below 400 ms, 95% of outcomes committed within 60 seconds and all within five minutes. Measure time to spendable credit separately.

---

## My final assessment

I would keep this version. It communicates our engineering priorities without overwhelming the reviewer with infrastructure details.

| Evaluation criterion | How the README addresses it |
|---|---|
| Decisions and tradeoffs | Five deliberate architectural choices |
| Correctness under failure | Atomicity, retries, recovery and corrections |
| Problem framing | Explicit provider and settlement assumptions |
| Scale and measurement | Concrete capacity calculations and targets |
| Technical validation | 140 successful test executions |
| Communication | One-page summary with links to supporting documents |

## Key Learnings:

1. Financial correctness takes priority over availability when transaction history is uncertain.
2. Authorization and transactional consistency are complementary protections.
3. We clearly distinguish what we have demonstrated from what still requires production validation.

**I consider Step 2 complete, pending your approval.** The next step is preparing the AI collaboration evidence, followed by our final technical review.

> Don't worry ai collaboration evidence, I will take care of this. Make a final review check if we have all in order and ready to submit

<details><summary>1 previous message</summary>

> I’ll check the submission against the original brief, rerun the Go proof, and verify the Markdown links, page limits, and Git handoff. I’ll leave the AI evidence to you and won’t change or publish anything.
</details>

# Final submission review

**Verdict: Almost ready to submit.** The technical submission is in good shape. I found one documentation improvement worth addressing and one mandatory Git handoff step.

I reviewed the repository against the original Draftea challenge, excluding the AI collaboration evidence you're handling personally.

## 1. Deliverables and page limits

I checked the rendered Markdown layout on both Letter and A4, including Mermaid diagrams.

| Deliverable | Limit | Actual | Status |
|---|---:|---:|---|
| [README.md](README.md) | 1 page | 1 | ✅ |
| [Assumptions](docs/assumptions.md) | 1 page | 1 | ✅ |
| [Architecture](docs/architecture.md) | 6 pages | 6 | ✅ |
| [Data and events](docs/data-and-events.md) | 5 pages | 5 | ✅ |
| [Operations](docs/operations.md) | 3 pages | 3 | ✅ |
| [Decision records](docs/decisions/) | 5–8 records | 8 | ✅ |
| Individual decision records | 1 page each | 1 each | ✅ |
| [Implementation specifications](specs/implementation.md) | Unlimited | Present | ✅ |
| [Go validation](src/README.md) | Optional | Complete | ✅ |
| AI collaboration evidence | Required | Your responsibility | — |

All documents fit their limits under the tested layout.

## 2. Mandatory challenge questions

I reviewed all nine questions from the original brief.

| # | Question | Evidence | Status |
|---|---|---|---|
| 1 | What happens when simultaneous bets exceed the balance? | ADR 02 + Go validation | ✅ |
| 2 | What happens when a placement times out and is retried? | ADR 02 + Go validation | ✅ |
| 3 | How do we settle 500,000 bets and recover from failure? | ADR 04 + architecture + capacity math | ✅ |
| 4 | How do we handle duplicates, ordering and corrections? | ADR 05 + data contracts | ✅ |
| 5 | How can we reconstruct and prove a balance? | Ledger design + Go validation | ✅ |
| 6 | What guarantees do downstream teams receive? | ADR 07 + event catalog | ✅ |
| 7 | What breaks first at 10× traffic? | Operations + future mitigation | ✅ |
| 8 | How is the code organized and why? | ADR 01 + architecture | ✅ |
| 9 | What did we deliberately leave out and why? | ADRs + assumptions + deferred work | ✅ |

All nine questions are addressed.

## 3. Technical validation

I reran the complete Go validation against a fresh PostgreSQL Docker container.

| Check | Result |
|---|---|
| Go version | 1.25.6 |
| PostgreSQL | 16.11 |
| Test cases | 14/14 passed |
| Total executions | 140/140 passed |
| Race detector | ✅ No races reported |
| Go formatting | ✅ Passed |
| Go vet | ✅ Passed |
| Dependency integrity | ✅ Passed |
| Shell script syntax | ✅ Passed |
| Execution time | 33.460 seconds |

I also checked repository integrity.

| Check | Result |
|---|---|
| Internal links and anchors | ✅ 77/77 |
| External URL availability | ✅ 43/43 |
| Mermaid diagrams | ✅ 5/5 rendered |
| Obvious credential or private-path references | ✅ None detected |
| Unresolved TODO/FIXME markers | ✅ None detected |
| Unnecessary generated files in submission tree | ✅ None detected |

## 4. Capacity and cost calculations

I independently recalculated the main figures using our documented assumptions.

| Metric | Recalculated | Status |
|---|---:|---|
| Peak balance reads | 240,000/s | ✅ |
| Bets during a 60-second burst | 720,000 | ✅ |
| Required settlement throughput | 8,637/s | ✅ |
| Three simultaneous market settlements | 12,091/s | ✅ |
| Proposed settlement processing capacity | 15,000/s | ✅ |
| Monthly estimate at month 6 | $25.1k–28.1k | ✅ |
| Monthly estimate at month 60 | $29k–32k | ✅ |
| Five-year history storage across two Regions | ~$8.1k/month | ✅ |

The arithmetic is consistent. These remain estimates, not measured production capacity or a refreshed vendor quotation.

---

# 5. Findings before submission

## 🟡 Finding 1 — Complete the withdrawal lifecycle

**Priority: Recommended before submission.**

Our [data and events document](docs/data-and-events.md#customer-approval) explains how we authorize withdrawals, reserve money and handle uncertain provider responses.

However, it doesn't explicitly describe every terminal outcome of a withdrawal.

For example, a customer requests a $300 withdrawal from a $1,000 wallet.

| Scenario | Available | Held | Withdrawn |
|---|---:|---:|---:|
| Initial balance | $1,000 | $0 | $0 |
| Withdrawal requested | $700 | $300 | $0 |
| Provider confirms success | $700 | $0 | $300 |
| Alternatively, provider confirms failure | $1,000 | $0 | $0 |
| Alternatively, provider times out | $700 | $300 | $0 |

Our existing design supports the intended behavior, but the documentation should make it explicit.

I recommend adding the following paragraph:

> **Withdrawal completion.** On confirmed success, transfer held funds to payout clearing. On definitive failure, return held funds to available. Apply each terminal outcome once per payout ID, atomically recording the ledger transfer, wallet version and event. Ignore identical duplicates and quarantine conflicting outcomes for reconciliation. Never release a hold solely because a request timed out.

This closes a potential interview question without expanding the architecture or Go implementation.

## 🔴 Finding 2 — Git repository has no commits

**Priority: Mandatory before submission.**

The repository currently has:

- Git initialized on `main`.
- All submission files untracked.
- Zero commits.
- No remote repository configured.

The challenge explicitly requires a Git repository.

Once you've completed the AI evidence and we've addressed the withdrawal clarification, we should:

1. Inspect the final files being included.
2. Create the initial commit.
3. Configure the delivery repository.
4. Verify that the reviewer can access it.
5. Confirm the submission works from a fresh checkout.

I haven't committed or published anything.

---

# 6. Assessment against Draftea's evaluation criteria

This is my qualitative assessment, not a predicted grade.

| Evaluation dimension | Weight | Assessment |
|---|---:|---|
| Decisions and tradeoffs | 25% | 🟢 Strong |
| Correctness under failure | 20% | 🟢 Strong, with the withdrawal clarification recommended |
| Problem framing | 15% | 🟢 Strong |
| Scale and measurement | 15% | 🟢 Strong design estimates; production load remains unverified |
| AI collaboration | 15% | Your responsibility |
| Communication | 10% | 🟢 Strong |

### What makes our submission stand out

- We justified a modular monolith based on the six-engineer team rather than defaulting to microservices.
- We demonstrated concurrency and financial correctness using real PostgreSQL.
- We challenged ambiguous requirements instead of silently inventing guarantees.
- We addressed account security beyond basic authentication.
- We quantified infrastructure costs and five-year retention.
- We explicitly documented where our design cannot guarantee zero financial loss.
- We separated validated behavior from proposed production capacity.

### What I would not add

- More Go test cases.
- A complete backend implementation.
- Kubernetes or additional microservices.
- More architecture decision records.
- New infrastructure experiments.
- Additional disaster recovery scope.

The challenge rewards engineering judgment, not implementation volume.

## Key Learnings:

1. All nine mandatory design questions are covered.
2. The submission meets the tested documentation limits and passes all executable validations.
3. The withdrawal lifecycle deserves one final clarification.
4. The remaining mandatory work is your AI evidence and the Git handoff.

**My recommendation:** Approve the small withdrawal documentation improvement, then freeze the technical content. After that, we'll be ready for the final repository handoff once you've completed your AI evidence.
