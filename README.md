# Kubernetes AI Agent

An AI agent that investigates a Kubernetes cluster using a local LLM
(Ollama) and a set of read-only tools, then answers questions about
pods, deployments, services, nodes, events, and storage.

> **Status:** investigation / observability only. The agent can **read**
> from the cluster but cannot change anything yet. Self-healing actions and
> exporting results to another server are planned — see
> [FUTURE_PHASES.md](FUTURE_PHASES.md).

## How it works

```
main (cmd/agent)
  └─ newLLM()                         # Ollama (or Groq fallback)
  └─ tools registered
       ├─ calculator
       ├─ web_search (SearXNG)
       └─ Kubernetes tools (skipped if no kubeconfig / not in-cluster)
  └─ internal/agent.Runner            # custom tool-calling loop (max 8 iterations)
  └─ prints the final answer
```

The LLM decides which tool to call; the runner executes it and feeds the
observation back (up to 8 iterations), then prints the final answer to stdout.

> Note: the runner is custom (not langchaingo's OpenAI functions agent)
> because that agent re-serializes tool-call arguments incorrectly, which
> stricter servers like Ollama reject with `invalid tool call arguments`.

## Tools

| Tool | Input | What it returns |
|------|-------|-----------------|
| `calculator` | math expression | numeric result |
| `web_search` | search query | top SearXNG results |
| `get_cluster_info` | `{}` | version, node/namespace/pod counts |
| `get_events` | `{"namespace","resourceName","resourceType"}` | namespace events, optionally filtered |
| `get_node_details` | `{"nodeName"}` | capacity/allocatable, conditions, taints, addresses |
| `get_node_metrics` | `{"nodeName"}` | current node CPU/memory usage (needs metrics-server) |
| `list_pods` | `{}` | names of all pods |
| `get_pod_details` | `{"namespace","podName"}` | full pod object (JSON) |
| `get_pod_events` | `{"namespace","podName"}` | events for a pod |
| `get_pod_logs` | `{"namespace","podName","containerName","previous","tailLines"}` | container logs |
| `get_pod_metrics` | `{"namespace","podName"}` | current pod CPU/memory usage (needs metrics-server) |
| `get_service` | `{"namespace","serviceName"}` | service type, cluster IP, ports, selector |
| `get_deployment_info` | `{"namespace","deploymentName"}` | replicas, strategy, selector, containers/resources |
| `get_deployment_status` | `{"namespace","deploymentName"}` | replica health and conditions |
| `get_deployment_events` | `{"namespace","deploymentName"}` | Deployment/ReplicaSet events |
| `get_deployment_history` | `{"namespace","deploymentName"}` | rollout revisions, images, change causes |
| `get_replicasets` | `{"namespace","deploymentName","replicaSetName"}` | ReplicaSets owned by a Deployment |
| `list_pvcs` | `{"namespace"}` | PersistentVolumeClaims in a namespace |
| `get_pvc_details` | `{"namespace","pvcName"}` | PVC spec, status, bound volume |
| `get_pvc_conditions` | `{"namespace","pvcName"}` | PVC conditions |
| `get_pvc_consumers` | `{"namespace","pvcName"}` | pods mounting the PVC |
| `get_pvc_events` | `{"namespace","pvcName"}` | events for a PVC |
| `get_pvc_usage` | `{"namespace","pvcName"}` | filesystem usage (needs `nodes/proxy`) |
| `list_pvs` | `{"status","storageClass"}` | PersistentVolumes, optionally filtered |
| `get_pv_details` | `{"name"}` | PV spec, status, claim reference |
| `get_pv_events` | `{"pvName"}` | events for a PV |
| `list_storage_classes` | `{}` | StorageClasses and their provisioners |
| `get_storage_class_details` | `{"name"}` | StorageClass parameters, reclaim policy, default flag |

Kubernetes tools are ignored (with a warning) when no cluster configuration
is available, so the agent still runs. Metrics tools require `metrics-server`;
`get_pvc_usage` additionally requires read access to `nodes/proxy`.

## Requirements

- Go 1.27+
- An Ollama server with an installed chat model (e.g. `llama3.1`, `qwen2.5`)
- Optional: a SearXNG instance with the JSON API enabled
- Optional: access to a Kubernetes cluster (kubeconfig locally, or in-cluster
  ServiceAccount)

## Configuration

Copy `.env.example` to `.env` and fill in values. The agent loads `.env`
automatically when the file exists; in-cluster it reads the same variables
from the environment (ConfigMap/Secret).

| Variable | Required | Default | Purpose |
|----------|----------|---------|---------|
| `OLLAMA_BASE_URL` | yes (or Groq) | — | Ollama URL; `/v1` is appended automatically if missing |
| `OLLAMA_MODEL` | no | `llama3.1` | Model name exactly as shown by `ollama list` |
| `GROQ_API_KEY` | fallback | — | Used only when `OLLAMA_BASE_URL` is empty |
| `LLM_MAX_TOKENS` | no | `2048` | Max tokens per LLM response (reasoning models need more) |
| `SEARXNG_BASE_URL` | no | `http://localhost:8090/` | SearXNG endpoint |
| `KUBECONFIG` | no | `~/.kube/config` | Kubeconfig path (local runs) |

Example for a local Ollama reachable over the network:

```env
OLLAMA_BASE_URL=http://100.119.23.123:11434
OLLAMA_MODEL=llama3.1
SEARXNG_BASE_URL=http://localhost:8090/
```

If the model name is wrong the first LLM call fails; check available models
with `ollama list` on the Ollama host.

## Build and run

```bash
go build ./...

# ask a question
go run ./cmd/agent -q "why is pod payment-7d9f in namespace default not ready?"

# or with the compiled binary
./agent -q "show rollout history for deployment api in namespace prod"
```

The `-q` flag defaults to a built-in sample question if omitted.

## Kubernetes access

- **Local runs:** uses `KUBECONFIG` or `~/.kube/config`.
- **In-cluster:** `NewClients()` tries `rest.InClusterConfig()` first, so the
  agent can run as a Pod using its ServiceAccount.

The ServiceAccount needs read-only RBAC for the resources the tools read:
`pods`, `pods/log`, `events`, `nodes`, `namespaces`, `services`,
`deployments`, `replicasets`, `persistentvolumeclaims`, `persistentvolumes`,
and `storageclasses`. Metrics tools need `metrics.k8s.io`, and
`get_pvc_usage` needs `get` on `nodes/proxy`. No write verbs are required.

## Project layout

```
cmd/agent/main.go                      entrypoint, LLM + tool wiring
internal/agent/runner.go               custom tool-calling loop
internal/tools/searxng.go              web_search tool
internal/tools/kubernetes/cluster/     client, cluster info, events, node tools
internal/tools/kubernetes/pods/        pod tools
internal/tools/kubernetes/deployment/  deployment and replicaset tools
internal/tools/kubernetes/services/    service tool
internal/tools/kubernetes/storage/     PVC, PV, and StorageClass tools
cli/run.go                             reserved for a CLI/REPL
```

## Current limitations

- Read-only: no restart, scale, rollback, or delete actions.
- Test coverage is minimal and there is no CI yet.
- No Dockerfile or Kubernetes manifests yet.
- No namespace allowlist; the agent can read anything its RBAC permits.
- Investigation results are printed to stdout only; nothing is exported to
  another server yet.
- The agent is a one-shot `-q` run, not a long-running service.
- Tool output is truncated by character count, not structured/typed.

Roadmap and planned phases are in [FUTURE_PHASES.md](FUTURE_PHASES.md).
