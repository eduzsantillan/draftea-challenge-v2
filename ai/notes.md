## How I used the agent

I used Codex as a design partner for the challenge. The plan was to work in rounds, discussing different approaches, understanding their trade-offs, and making decisions before moving forward with the implementation.

## Where I challenged the agent

- **Shared Wallet library:** The agent initially proposed implementing functionalities like deducting money through a shared Wallet library. I questioned this approach because it would introduce deployment dependencies between components whenever Wallet business rules changed. After discussing different alternatives, we decided to go with a modular monolith with independently scalable workloads and a coordinated release.
- **"Rounds":** The agent didn't initially understand what I meant by "rounds." However, I actually liked the way it structured the discussion around decision gates, so I decided to keep that approach.
- **Rollback strategy:** When discussing deployment strategies, I questioned what would happen if we needed to roll back a Settlement change but accidentally reverted an unrelated security fix in another component. We acknowledged this limitation and documented a potential mitigation for future work.
- **Deposit verification:** The agent proposed an alternative that relied on reconciliation after crediting funds. I challenged this approach because it introduced another scenario where money could already be outside the platform before we detected the problem. I also questioned whether adding another provider verification request was worth the latency, considering that users could lose their desired odds while waiting for a deposit.
- **Balance consistency:** I pointed out that users are aware of their own actions, like placing a bet, but they don't necessarily know when a bet has been settled. I wanted users to be able to request an updated balance without having to wait for the cache to refresh.
- **Overengineering:** The agent tended to overengineer some aspects of the challenge without being asked to. It raised valid concerns, but some were beyond the scope of the exercise. I had to ask it to revisit the original requirements, simplify the remaining discussions, and avoid losing track of what the challenge was actually asking for.
- **PDF previews:** While working on the architecture deliverable, the agent generated PDF previews even though the requested format was Markdown. When I pointed this out, it explained that the PDFs were only used to validate pagination and wouldn't be included in the repository. I was fine with that.

## What I verified and how

Before moving forward with the Go implementation, I asked the agent to provide a list of the scenarios we intended to validate and their expected outcomes.

We ran 14 test cases against a real PostgreSQL instance using Docker, covering concurrent spending, duplicate requests, transaction rollbacks, market closure, and ledger consistency, among others.

One scenario I was particularly interested in was having two concurrent bets of MXN 80 against a wallet with MXN 100. Only one bet should be accepted, leaving MXN 20 available.

All 14 cases passed across 10 repetitions with the Go race detector enabled.

These results helped validate the financial correctness of the proposed transaction approach under the tested scenarios, but they don't prove that the architecture can handle the expected production throughput. That still requires load testing.

## Final thoughts

I found the agent particularly useful for exploring alternatives and identifying failure scenarios. However, I often had to bring the discussion back to the business requirements, question the additional complexity, and decide which risks were acceptable for the scope of the challenge.