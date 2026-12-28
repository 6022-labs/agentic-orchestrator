# AgenticAI Orchestrator

This repository owns the code for the AgenticAI Orchestrator. The orchestrator mirrors on-chain agent identities (agent identity + chain synchronizer), brokers multi-agent conversations, and invokes each agent's own runtime (agentic-agent-node) discovered via its ENS url record in the AgentEnsRegistry and its `/.well-known/6022` card. Chat platforms (Slack) and the web console are thin translators in front of it.

It is one Go module with two hosts:

- `gateway_host` (`src/gateway_host`): public API and authentication, default port `3000`. It verifies chat-platform webhooks (`/channels/{channel}/webhooks/*`) and forwards everything else to the runtime. Readiness at `/ready`, which fails until the runtime answers.
- `runtime_host` (`src/runtime_host`): agent identity and chain synchronizer, agent swarm broker, Slack bridge. Default port `5001`, listens on `127.0.0.1` unless `RUNTIME_HOST__LISTEN_ADDRESS` says otherwise, API routes under `/internal`, readiness at `/internal/ready`. Only the gateway should reach it.

## How to run the orchestrator

You need Docker with Compose. Then run:

```bash
docker compose up
```

This runs both hosts on Polygon Amoy (public RPC), with one Postgres database, pgAdmin, Redis and a Grafana observability stack. The runtime port is not published.

- Web console: `http://localhost:3000/` (its nginx forwards `/api/*` to the gateway set in `GATEWAY__BASE_URL`, prefix stripped)
- Gateway API: `http://localhost:5000/`
- pgAdmin: `http://localhost:5050/` (password `root`)
- Grafana: `http://localhost:3001/`

An older local Postgres volume holds the previous per-domain databases: run `docker compose down -v` once.

### On a local chain

```bash
docker compose -f docker-compose.yml -f docker-compose.local-chain.yml up
```

Adds an Anvil chain (id `31337`, RPC `http://localhost:8545`) with the 6022 contracts deployed from
[agentic-smart-contracts](https://github.com/6022-labs/agentic-smart-contracts); the runtime switches to it.
Names on it don't resolve through public ENS. Reset the chain and the database together with `down -v` on the same two files.

## Images

All Go images build from the repo root:

- `Dockerfile`: all-in-one (nginx + gateway + runtime + web console, tini as PID 1). nginx listens on `5000`: console at `/`, gateway behind `/api`, Slack webhooks at `/channels/`. The runtime port is never exposed.
- `src/gateway_host/Dockerfile` and `src/runtime_host/Dockerfile`: one host each.
- `web/Dockerfile`: the console alone, built from `web/`.

```bash
docker build -t agentic-orchestrator .
```

CI publishes them as `agentic-orchestrator`, `agentic-orchestrator-gateway`, `agentic-orchestrator-runtime` and `agentic-orchestrator-web`. The runtime replaces the registry, registry-synchronizer, conversation-broker, slack-bridge-internal and slack-bridge-external images, which are no longer published; its telemetry service name is `6022-Orchestrator-Runtime`, so dashboards or alerts on their old names need updating.

## Settings

Each host reads `appsettings.json` and environment variables (`SECTION__KEY`); the `appsettings.example.json` files list the keys.

- With one image per host, set `RUNTIME_CLIENT__BASE_URL` on the gateway (default `http://127.0.0.1:5001`) and `RUNTIME_HOST__LISTEN_ADDRESS` on the runtime. Host keys start with `GATEWAY_HOST__` or `RUNTIME_HOST__`; the former `HOST__*` keys are not read.
- The runtime needs both `RPC_NODE__HTTP_URL` and `RPC_NODE__WS_URL`: the synchronizer follows the chain over WebSocket.
- `LOGGING__LEVEL` sets the log level on both hosts (default `info`). `LOG_LEVEL` is not read.

## Slack

Set `SLACK__ENABLED=true` on both hosts. The gateway alone gets `SLACK__SIGNING_SECRET`; the runtime gets `SLACK__BRIDGE_ID`, `SLACK__APP_ID`, `SLACK__BOT_TOKEN` and `VERIFY_WALLET_OWNERSHIP__ORCHESTRATOR_FRONT_BASE_URL`. Point the app's event and command URLs (see `slack_app_manifest.json`) at `https://<gateway>/channels/slack/webhooks/events` and `https://<gateway>/channels/slack/webhooks/commands/<command>`.

## Postgres behind a private CA

The runtime can verify its database against a private CA:

- `DATABASE__CA_CERTIFICATE`: the CA certificate as PEM text. When set, the connection must use TLS and the server certificate must chain to this CA. Plaintext and the `sslmode` fallbacks are never tried, and only the first host of a multi-host `DATABASE__URL` is used.
- `DATABASE__TLS_SERVER_NAME` (optional): the name to verify in the server certificate, for a proxy whose host differs from that name. Defaults to the `DATABASE__URL` host.

Leave both empty to keep the `sslmode` of `DATABASE__URL` in charge.

## Git hooks

```bash
make hooks
```

On commit: formats staged Go/TS files and scans for secrets. On push: builds, lints and runs the unit tests.

## License

MIT — see [LICENSE](LICENSE).
