# AGENTS.md

Guidance for AI agents working in this repository.

## Project
Kubernetes AI agent (Go). Module: `github.com/moawedmohamed/go-ai-agent`.
- `cmd/agent/main.go` — entrypoint, LLM + tool wiring
- `internal/agent/` — custom tool-calling runner
- `internal/tools/` — tools; Kubernetes tools grouped by resource under `internal/tools/kubernetes/<group>/`

## Verify before every commit
Run all of these and fix failures first:
```sh
gofmt -w <changed-files>
go build ./...
go vet ./...
go test ./...
```
Do not commit if any fail.

## Workflow rules
1. **One task = one branch = one PR.** Check the PR state before pushing (`gh pr view <n>`); never push to a branch whose PR is already merged — create a new branch instead.
2. **Decide the base branch up front** (usually `main`). Base feature work off the branch that already contains its dependencies.
3. **Stage only intended files.** Review `git status` and `git diff` before `git add`. Never commit secrets or binaries.
4. **Finish one resource before starting the next** (e.g., complete StorageClass before starting PV).
5. **Write output files only when the editor buffer is settled.** If a file keeps reverting, the user's editor has a stale buffer — tell them to close/reload it before rewriting.

## Tool conventions (Kubernetes)
- New resource group → its own package, e.g. `internal/tools/kubernetes/storage/` (`package storage`).
- Each tool implements `tools.Tool`:
  ```go
  func (t X) Name() string
  func (t X) Description() string
  func (t X) Call(ctx context.Context, input string) (string, error)
  ```
- Parse JSON input with `json.Unmarshal`, validate required fields, wrap errors with `%w`.
- Register every new tool in `cmd/agent/main.go` inside the Kubernetes `else` block.
- Naming: tool structs as `<Name>Tool`/`<Name>Client`/`<Name>` consistently; input structs as `<Name>Input`; verify struct field names before wiring (e.g. `Client`, not `Clinet`).
- Prefer full import paths: `github.com/moawedmohamed/go-ai-agent/...` (never bare `internal/...`).
