# Standards Map — AEEF Transform (Tier 2)

This document maps every AEEF production standard to its concrete implementation in this repository.

## PRD-STD-001: Prompt Engineering

| Requirement | Implementation | Location |
|---|---|---|
| Project-specific AI tool config | CLAUDE.md per stack | `stacks/{ts,py,go}/CLAUDE.md` |
| IDE-level AI constraints | .cursorrules per stack | `stacks/{ts,py,go}/.cursorrules` |
| Prompt template references | Provenance record field | `shared/schemas/ai-provenance.schema.json` |

## PRD-STD-002: Code Review

| Requirement | Implementation | Location |
|---|---|---|
| AI disclosure in PRs | PR template with AI fields | `shared/.github/pull_request_template.md` |
| Human review before merge | Branch protection (CI gate) | `stacks/{ts,py,go}/.github/workflows/ci.yml` |
| AI code review checklist | Checklist document | `shared/policies/code-review-checklist.md` |

## PRD-STD-003: Testing

| Requirement | Implementation | Location |
|---|---|---|
| Coverage thresholds | 80% line / 70% branch | CI configs, vitest.config.ts, pyproject.toml |
| Mutation testing | Stryker / mutmut / go-mutesting | CI pipeline (non-blocking → blocking at Phase 3) |
| Test quality verification | Mutation score thresholds | `shared/quality-gates/gate-definitions.yaml` |

## PRD-STD-004: Security Scanning

| Requirement | Implementation | Location |
|---|---|---|
| SAST (every PR) | Semgrep with 10+ rules per stack | `stacks/{ts,py,go}/.semgrep/` |
| Secret detection (every commit) | GitLeaks pre-commit + CI | `shared/.pre-commit-config.yaml`, CI pipelines |
| AI-specific SAST rules | Hallucinated crypto, deprecated crypto, SQL injection, XSS, auth | `.semgrep/` directories |
| Additional Python SAST | Bandit | Python CI pipeline |

## PRD-STD-005: Documentation

| Requirement | Implementation | Location |
|---|---|---|
| Provenance records | Generator scripts per stack | `stacks/{ts,py,go}/scripts/` |
| Provenance schema | JSON Schema validation | `shared/schemas/ai-provenance.schema.json` |
| Schema validation CI | Automated validation step | CI pipelines (schema-validation job) |

## PRD-STD-006: Performance

| Requirement | Implementation | Location |
|---|---|---|
| KPI collection | Collector scripts per stack | `stacks/{ts,py,go}/scripts/` |
| KPI schema | JSON Schema validation | `shared/schemas/kpi-dashboard.schema.json` |
| Baseline metrics | Phase 1 checklist item | `shared/checklists/phase-1-foundation.md` |

## PRD-STD-007: Quality Gates

| Requirement | Implementation | Location |
|---|---|---|
| Gate definitions | YAML config with thresholds | `shared/quality-gates/gate-definitions.yaml` |
| CI enforcement | Multi-job pipelines per stack | `stacks/{ts,py,go}/.github/workflows/ci.yml` |
| Final quality gate job | Depends on all gate jobs | `quality-gate` job in each CI pipeline |

## PRD-STD-008: Dependency Compliance

| Requirement | Implementation | Location |
|---|---|---|
| SCA scanning | npm audit / pip-audit / govulncheck | CI pipelines (sca job) |
| License compliance | License checker per stack | CI pipelines (license check step) |
| Container scanning | Trivy | CI pipelines (Trivy step) |
| Prohibited licenses | GPL-2.0, GPL-3.0, AGPL-3.0, SSPL-1.0 | `shared/quality-gates/gate-definitions.yaml` |

## PRD-STD-009: Autonomous Agent Governance

| Requirement | Implementation | Location |
|---|---|---|
| Agent registry | YAML registry with 4 agents | `shared/agent-sdlc/agents/registry.yaml` |
| Agent contracts | Per-agent YAML contracts | `shared/agent-sdlc/contracts/` |
| Handoff templates | Markdown templates | `shared/agent-sdlc/handoffs/` |
| Role prompts | Scoped prompt files | `shared/agent-sdlc/prompts/` |
| Agent contract schema | JSON Schema | `shared/schemas/agent-contract.schema.json` |
| Handoff artifact schema | JSON Schema | `shared/schemas/handoff-artifact.schema.json` |
| Hook contract schema | JSON Schema | `shared/schemas/hook-contract.schema.json` |
| Gate decision schema | JSON Schema | `shared/schemas/gate-decision.schema.json` |
| Run-ledger entry schema | JSON Schema | `shared/schemas/run-ledger-entry.schema.json` |
| PR metadata validation | CI gate for AI fields | `shared/quality-gates/gate-definitions.yaml` |

## Cross-Cutting Concerns

| Concern | Implementation | Location |
|---|---|---|
| Acceptable use policy | Full policy document | `shared/policies/acceptable-use-policy.md` |
| Incident response | AI-specific procedure | `shared/policies/incident-response-ai.md` |
| Transformation checklists | 3 phase checklists | `shared/checklists/phase-{1,2,3}-*.md` |
| Architecture decisions | ADR documents | `shared/docs/decisions/` |
| MCP/A2A adaptation profile | External orchestrator policy | `shared/docs/adaptation/mcp-a2a-adaptation.md` |
| Remediation tracking | JSON Schema + tracker | `shared/schemas/ai-remediation-program.schema.json` |
