# CLAUDE.md — AEEF Transformation Tier (Go)

## Project Context
This is an AEEF Tier 2 (Transformation) Go reference implementation using Chi v5, enforcing PRD-STD-001 through PRD-STD-009.

## Stack
- Runtime: Go 1.23+
- Framework: Chi v5
- Linting: golangci-lint
- Testing: go test with -race -coverprofile
- Mutation Testing: go-mutesting
- SAST: Semgrep + govulncheck
- SCA: govulncheck + Trivy

## Mandatory Rules
1. Never commit secrets, API keys, or credentials
2. All exported functions must have doc comments
3. Use parameterized queries — never fmt.Sprintf SQL
4. All new code must have tests (80% coverage minimum)
5. Do not use deprecated crypto (MD5, SHA1)
6. All new dependencies must be justified in PR description
7. Run `golangci-lint run && go test -race ./...` before suggesting changes
8. Follow existing code patterns in internal/

## Architecture
- `cmd/server/` — Application entrypoint
- `internal/health/` — Health check handlers
- `internal/middleware/` — HTTP middleware
- `internal/routes/` — Route handlers
- `internal/services/` — Business logic
- `scripts/` — Tooling scripts (provenance, KPI, schema validation)

## AI Agent Integration
- Agent contracts: `../../shared/agent-sdlc/contracts/`
- Handoff templates: `../../shared/agent-sdlc/handoffs/`
- Always create provenance records for generated code
- Validate schemas before commit

## Quality Gates
All PRs must pass: golangci-lint → go vet → test (80% coverage) → SAST → SCA → license → schema validation
