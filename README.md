# Kubernetes AI Agent

An AI agent that investigates a Kubernetes cluster using a local LLM
(Ollama) and a set of read-only tools, then answers questions about
deployments, pods, and cluster state.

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
| `list_pods` | `{}` | names of all pods |
| `get_pod_details` | `{"namespace","podName"}` | full pod object (JSON) |
| `get_pod_events` | `{"namespace","podName"}` | events for a pod |
| `get_pod_logs` | `{"namespace","podName","containerName","previous","tailLines"}` | container logs |
| `get_deployment_info` | `{"namespace","deploymentName"}` | replicas, strategy, selector, containers/resources |
| `get_deployment_status` | `{"namespace","deploymentName"}` | replica health and conditions |
| `get_deployment_events` | `{"namespace","deploymentName"}` | Deployment/ReplicaSet events |
| `get_deployment_history` | `{"namespace","deploymentName"}` | rollout revisions, images, change causes |

Kubernetes tools are ignored (with a warning) when no cluster configuration
is available, so the agent still runs.

## Requirements

- Go 1.27+
- An Ollama server with an installed chat model (e.g. `llama3.1`, `qwen2.5`)
- Optional: a SearXNG instance with the JSON API enabled
- Optional: access to a Kubernetes cluster (kubeconfig locally, or in-cluster
  ServiceAccount)

## Configuration

Copy `.env.example` to `.env` and fill in values. The agent loads `.env`
automatically.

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
- **In-cluster:** `NewClient()` tries `rest.InClusterConfig()` first, so the
  agent can run as a Pod using its ServiceAccount. The ServiceAccount needs
  RBAC permissions for the resources the tools read (pods, events, logs,
  deployments, replicasets, nodes, namespaces).

## Project layout

```
cmd/agent/main.go                     entrypoint, LLM + tool wiring
internal/agent/runner.go              custom tool-calling loop
internal/tools/searxng.go             web_search tool
internal/tools/kubernetes/client.go   kube client (in-cluster or kubeconfig)
internal/tools/kubernetes/cluster_info.go
internal/tools/kubernetes/pods/       pod tools (package pods)
internal/tools/kubernetes/deployment/ deployment tools (package deployment)
cli/run.go                            reserved for a CLI/REPL
```

## Current limitations

- Read-only: no restart, scale, rollback, or delete actions.
- No unit tests or CI yet.
- No Dockerfile or Kubernetes manifests yet.
- Investigation results are printed to stdout only; nothing is exported to
  another server yet.
- The agent is a one-shot `-q` run, not a long-running service.

Roadmap and planned phases are in [FUTURE_PHASES.md](FUTURE_PHASES.md).
