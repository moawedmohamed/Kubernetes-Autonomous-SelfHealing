# Next Steps — Ship an In-Cluster Investigating Agent (Next Few Days)

Goal: get the current read-only agent **running inside the Kubernetes cluster**
and able to **investigate real issues** (bad rollouts, CrashLoopBackOff, failing
pods, node pressure) end-to-end, on a test cluster, within ~5 working days.

Assumes: one model endpoint (Ollama over the network), Go 1.27, `kind`/`minikube`
for a test cluster.

---

## Definition of Done (for this sprint)

- [ ] Multi-stage `Dockerfile` builds a small image; `.dockerignore` added.
- [ ] Manifests create: `Namespace`, `ServiceAccount`, read-only `ClusterRole`
      + binding, `ConfigMap`, `Secret`, and a running workload (Deployment).
- [ ] The pod **reaches the Ollama endpoint** and successfully calls at least one
      k8s tool from inside the cluster.
- [ ] Agent produces a root-cause summary for an intentionally broken workload
      (e.g. `ImagePullBackOff` or `CrashLoopBackOff`) on a test cluster.
- [ ] Can be triggered per incident (Job/HTTP) or reacts to Warning events.
- [ ] `go build`, `go vet`, `go test`, and a basic CI workflow pass.
- [ ] README documents deploy + RBAC + configuration.

---

## Day 1 — Containerize + first manifest set

Focus: get it onto a cluster at all.

- [ ] Multi-stage `Dockerfile`:
  - builder stage `golang:1.27` → `CGO_ENABLED=0 go build -o /agent ./cmd/agent`
  - final stage `gcr.io/distroless/static` (or `alpine`), non-root user
- [ ] `.dockerignore` (`.git`, `agent`, `*.env`, `node_modules`-style noise)
- [ ] `deploy/` manifests:
  - `namespace.yaml`
  - `serviceaccount.yaml`
  - `rbac.yaml` (read-only ClusterRole — see RBAC list below)
  - `configmap.yaml` (`OLLAMA_BASE_URL`, `OLLAMA_MODEL`, `LLM_MAX_TOKENS`,
    `SEARXNG_BASE_URL`, `NAMESPACE_ALLOWLIST`)
  - `secret.yaml` template for `GROQ_API_KEY` (optional)
  - `deployment.yaml` (start minimal; becomes long-running on Day 2)
- [ ] Build image locally and `kind load docker-image` (or minikube load).

**Blocker to resolve first:** can a pod reach `OLLAMA_BASE_URL`
(currently `http://100.119.23.123:11434`)? That IP looks like a Tailscale/private
address. If not reachable from the cluster, choose one:
  - (a) expose Ollama via a `Service`/`ExternalName`,
  - (b) run Ollama in-cluster (heavier), or
  - (c) use host networking / node IP and allowlist it.

Test from a debug pod:
`kubectl run -it --rm curl --image=curlimages/curl -- curl -s $OLLAMA_BASE_URL/api/tags`

### RBAC (read-only, least privilege)

```
apiGroups: [""]
  resources: [pods, pods/log, events, nodes, namespaces, services, persistentvolumeclaims]
  verbs: [get, list, watch]
apiGroups: [apps]
  resources: [deployments, replicasets, statefulsets, daemonsets]
  verbs: [get, list, watch]
apiGroups: [networking.k8s.io]
  resources: [ingresses]
  verbs: [get, list, watch]
```
No `create/update/patch/delete` yet — this sprint stays read-only.

---

## Day 2 — In-cluster runtime, config, and health

Focus: make it a proper in-cluster service, not just a one-shot binary.

- [ ] Long-running mode: add a `-serve` flag (or env toggle). Keep `-q` one-shot.
- [ ] Add `GET /healthz` and `GET /readyz` (minimal `net/http` server).
- [ ] Add `POST /investigate` handler that runs the agent for a given
      question/namespace and returns the answer (reuse `internal/agent.Runner`).
- [ ] `NAMESPACE_ALLOWLIST` config: tools reject namespaces outside it
      (defense in depth, even for reads).
- [ ] Structured logging with `log/slog` (JSON) instead of `log.Printf`.
- [ ] Deploy to test cluster; confirm pod is Ready and `/healthz` passes.
- [ ] From inside the pod, verify k8s tools work:
      `curl -X POST .../investigate -d '{"q":"list pods in default"}'`

Notes:
- `internal/tools/kubernetes/client.go` already prefers `InClusterConfig()` —
  this works once the ServiceAccount + RBAC exist.
- Keep the `.env` load optional when running in-cluster (env comes from ConfigMap).

---

## Day 3 — Investigation depth (close the real gaps)

Focus: the agent must have the data it needs to diagnose.

- [ ] Node tools: `list_nodes`, `get_node_info` (capacity/allocatable, taints,
      conditions), `get_node_events`, `get_pods_on_node`.
- [ ] Namespace event listing: `get_events(namespace, type=Warning)`.
- [ ] Richer `list_pods` output: phase, restarts, node, age, last reason
      (`CrashLoopBackOff`, `ImagePullBackOff`, etc.).
- [ ] Workload tools (as time allows): services, ingresses, statefulsets,
      daemonsets, PVCs.
- [ ] Metrics (optional): read `metrics.k8s.io` for pod/node CPU/memory.
- [ ] **Size-bounded, structured tool output** (JSON, capped length) so large
      lists don't blow the LLM context (extend `MaxObsChars` handling).

---

## Day 4 — Diagnosis + triggering

Focus: turn tool calls into a root-cause answer, and run it automatically.

- [ ] Diagnosis layer: a focused prompt/system that correlates
      events + logs + deployment status/rollout history into a concise
      **root cause + evidence + suggested fix** (no mutations).
- [ ] Trigger options (pick at least one):
  - [ ] Job/CronJob that investigates known-bad namespaces on a schedule.
  - [ ] Lightweight event watcher: react to `Warning` events /
        `CrashLoopBackOff` / failed rollouts.
  - [ ] HTTP endpoint (`POST /investigate`) driven by an external caller.
- [ ] Stable **JSON result schema** (question, namespace, tools used,
      findings/root cause, evidence, timestamps) printed as JSON-lines or
      returned from the endpoint — foundation for the later result exporter.
- [ ] Respect allowlist + rate limit how often a workload is re-investigated.

---

## Day 5 — Tests, CI, hardening, end-to-end proof

Focus: confidence and a demo.

- [ ] Unit tests using `k8s.io/client-go/kubernetes/fake` for tools
      (happy path + error/empty + namespace-allowlist rejection).
- [ ] Tests for `Runner` tool-loop (no real LLM: stub `llms.Model`).
- [ ] GitHub Actions: `go build ./...`, `go vet ./...`, `go test ./...`.
- [ ] Security review: confirm RBAC is read-only; no secrets logged;
      allowlist enforced; image runs non-root, read-only rootfs.
- [ ] **End-to-end demo on kind/minikube:**
  1. deploy a broken workload (e.g. image `nginx:doesnotexist` → ImagePullBackOff,
     or a crashing container),
  2. trigger the agent,
  3. agent returns the root cause with evidence.
- [ ] Update `README.md` (deploy steps, RBAC, config) and tick off
      `FUTURE_PHASES.md` items that are now done.

---

## If time is short — the minimum viable sprint

Do these (in order) and defer the rest:

1. Dockerfile + ServiceAccount + read-only RBAC + ConfigMap + Deployment.
2. Verify in-cluster Ollama reachability + one k8s tool call.
3. `POST /investigate` (or a Job) + richer `list_pods` + namespace events.
4. End-to-end root-cause demo on kind.
5. `README` deploy section.

Defer: metrics, worker#### tools beyond deployments/pods, event watcher
(fallback to Job/HTTP trigger), multi-provider LLM.

---

## Risks / watch-outs

- **LLM reachability from the pod** is the #1 risk — validate on Day 1.
- **Context size:** large event/log dumps will truncate or fail; keep outputs
  bounded and summarized.
- **RBAC scope:** cluster-wide read may be too broad for some clusters; support
  `Role`/`RoleBinding` per namespace as an alternative to `ClusterRole`.
- **Model quality:** small local models may struggle to correlate; consider a
  larger model for the diagnosis step only.
- **Stay read-only** this sprint; do not add mutation verbs until Phase 5
  (guarded self-healing) with approval modes.
