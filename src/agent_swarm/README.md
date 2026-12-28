# Agent swarm

Bridge-agnostic conversation orchestrator. Manages conversations, participants, and the agent-processing daemon. A bridge (Slack today) runs in the same process: it calls this domain's use cases through its own adapter (`channel_slack_agent_swarm`), and this domain hands completions back through a `ConversationCompletionDeliveryStrategyInterface`, one per bridge kind (`agent_swarm_channel_slack`).

## Message persistence: single writer

All messages — whether authored by a user or an agent — are persisted exclusively through `IngestMessage`. The broker's processor never writes to `conversation_messages` itself.

**Agent completion flow:**

```
Daemon → resolve ENS url record (AgentEnsRegistry) → /.well-known/6022 → agent node /responses → completion
  → delivery strategy of the bridge's kind (bounded by completion_delivery.timeout_seconds)
    → bridge delivers to platform (e.g. Slack chat.postMessage)
    → platform sends the posted message back as an event
      → bridge calls IngestMessage(conversationId, participantId, content)
        → broker persists the message
```

The processor is stateless regarding message persistence: it invokes the remote agent node, delivers the completion, and optionally concludes. The bridge owns the write path. Node discovery (ENS `url` text record → 6022 card → dialect endpoint) is cached per ENS domain (`remote_agent_resolution.cache_ttl_seconds`, default 300s). Roles and addresses are read from the agent identity domain on every use, in process. Calls to a node that answers HTTP 402 (x402 payment required) carry a zero-amount x402 v2 signature proving the broker's identity: signed fresh for every call, since each signature is single-use, from the node's cached challenge, or after a 402 from the new one, with one retry. The orchestrator has no wallet to pay with yet (planned), so for now an agent with no free price for it stays unreachable.

**Why this pattern:**

- **Single write path** — `IngestMessage` is the only entry point into `conversation_messages`, regardless of author. No dual-write, no special cases.
- **Delivery-accurate state** — the broker's message history reflects exactly what was delivered to the platform. If the bridge didn't deliver it, it's not stored.
- **Bridge symmetry** — every bridge (Slack, web, headless) follows the same flow. No bridge-specific persistence logic in the broker.

## Reopen semantics

`IngestMessage` reopens a concluded conversation only when the author is human (unpaired user or paired human-agent). AI agent messages (clone, expert, facilitator) do not reopen — they may legitimately post a final completion into a concluded conversation.
