# Future Phases

Planned evolution of the agent from a read-only investigator into an
in-cluster autonomous self-healing service whose findings are piped to an
external server.

Legend: `[ ]` todo, `[~]` in progress, `[x]` done.

## Phase 0 — Usable foundation

- [x] Local LLM support via Ollama (OpenAI-compatible API)
- [x] Wire all investigation tools into the agent
- [x] Graceful degradation when SearXNG or Kubernetes is unavailable
- [x] Basic `-q` question flag
- [ ] Interactive REPL / long-running mode
- [x] README and configuration docs
- [x] `.env.example`

## Phase 1 — Tests and CI

- [~] Unit tests with `k8s.io/client-go/kubernetes/fake` (ingress tool covered; PR pending)
- [ ] Tests for input parsing and error paths in every tool
- [ ] GitHub Actions: `go build`, `go vet`, `go test`
- [ ] `golangci-lint`

## Phase 2 — Richer investigation

- [x] Node details: capacity/allocatable, taints, conditions (`get_node_details`)
- [x] Node metrics via metrics-server (`get_node_metrics`)
- [ ] Node events (`get_node_events`) and pods on a node (`get_pods_on_node`)
- [x] Service investigation (`get_service`)
- [x] Storage tools: PVCs, PVs, and StorageClasses
- [~] Ingress investigation (`get_ingress`) — implemented, PR pending
- [ ] StatefulSets, DaemonSets, and Jobs
- [x] Namespace-scoped event listing with optional resource filters (`get_events`)
- [x] `metrics-server` reads (CPU/memory usage) for pods and nodes
- [ ] Richer `list_pods` (status, restarts, node, age)
- [ ] Diagnosis layer: correlate events + logs + rollout history into a root-cause summary
- [~] Structured, size-bounded tool output (currently character truncation in the runner)

## Phase 3 — Run in the cluster

- [ ] Dockerfile (multi-stage build)
- [ ] Kubernetes manifests: Deployment, ServiceAccount, RBAC (least privilege), ConfigMap, Secret
- [ ] Helm chart
- [ ] Health/readiness endpoints and structured logs
- [ ] ServiceAccount RBAC scoped to the namespaces the agent may inspect
- [ ] ConfigMap-driven namespace allowlist

## Phase 4 — Pipe results to another server

The agent will emit each investigation/healing result to an external system.

- [ ] Define a stable JSON result schema (question, findings, tools used, actions, timestamps)
- [ ] Output adapters, selectable by config:
  - [ ] HTTP `POST` webhook
  - [ ] Message queue (NATS / Kafka / Redis Streams)
  - [ ] stdout JSON-lines for sidecar/log shipping
- [ ] Retry with backoff + dead-letter handling for the exporter
- [ ] At-least-once delivery and idempotency keys

## Phase 5 — Self-healing (guarded)

Actions must be safe, explicit, and auditable.

- [ ] Approval modes: `off` (observe only), `suggest`, `approve` (human-in-the-loop), `auto`
- [ ] Dry-run for every action
- [ ] Actions: `rollout_restart`, `rollout_undo`, `scale`, delete completed/evicted pods, `cordon`/`drain`
- [ ] Policy engine: namespace allowlist, action allowlist, rate limits
- [ ] Audit log of every action and its result
- [ ] Idempotency and rollback guidance
- [ ] Result reporting back through the Phase 4 exporter

## Phase 6 — Autonomy and operations

- [ ] Watch/event-driven mode (react to Warning events, CrashLoopBackOff, failed rollouts)
- [ ] Feedback loop: check that a healing action actually recovered the workload
- [ ] Metrics and dashboards (self-healing attempts, success rate)
- [ ] Tracing
- [ ] On-call summary reports

## Safety principles

- Read-only by default; write actions are opt-in and off by default.
- Least-privilege RBAC; start with read-only ClusterRole, add verbs only per action.
- Namespace allowlist before any mutation.
- Every action is dry-run-first, logged, and attributable.
- Human approval mode required until the agent has a proven track record.
