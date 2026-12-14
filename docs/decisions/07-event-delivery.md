# 07 · Deliver one fact to several teams

**Accepted · Round 3 · SQS for settlement jobs, Kafka for downstream facts**

One settlement worker must process a job. Several teams need independent copies of a committed fact. A shared work queue cannot provide both semantics. Keep settlement commands separate from integration events.

| Distribution | Benefit | Tradeoff |
|---|---|---|
| A · [SNS Standard to SQS per team](https://docs.aws.amazon.com/sns/latest/dg/sns-sqs-as-subscriber.html) | Independent backlogs and retries. Reuse queue operations. | Unordered duplicates, per-copy costs and a separate replay path. |
| B · [EventBridge](https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-archive.html) | Flexible routing and managed archive replay. | Replay can reorder facts. More routing rules and quotas to manage. |
| C · [Kafka](https://kafka.apache.org/41/getting-started/introduction/) | Independent offsets, replay and partition order. | Partition planning, publisher ordering and lag management. Attractive if already operated. |

**Choose C.** Reporting can rebuild yesterday's view while Risk follows live events. Give each team an independent consumer group. Separate bet facts, restricted wallet postings and private refresh hints by topic and access policy. No consumer can turn a replay into a settlement command.

**Publication.** Keep the transactional outbox. Start with bounded, indexed polling by the existing publisher; claim with short leases, send outside the transaction and retry unacknowledged entries with original IDs. [Change capture](https://www.postgresql.org/docs/current/logicaldecoding-explanation.html) avoids polling but adds connector and replication-slot recovery. Consider it if polling degrades placement.

**Cost.** Six engineers operate two messaging paths. Budget for managed Kafka, replicated storage, skewed partitions and replay traffic. Monitor consumer lag and protect SQS dispatch from Kafka stalls. Reconsider A if replay is rare and Kafka's cost or on-call burden outweighs its benefits.

**Limits.** [At-least-once delivery](../data-and-events.md#downstream-contract), not exactly-once business effects. Kafka orders appends within a partition, not across wallets. Retention limits replay; the immutable five-year financial record remains separate.
