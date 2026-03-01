# AEEF Transform — Tier 2 Reference Implementation

[![Release](https://img.shields.io/github/v/release/BalrogEG/aeef-transform?display_name=tag)](https://github.com/BalrogEG/aeef-transform/releases)

[![AEEF Standards](https://img.shields.io/badge/AEEF-Tier%202%20Transform-blue)](https://aeef.ai/reference-implementations/transform/)

**6-month transformation rollout with CI/CD, agent SDLC, and metrics.**

This is the Tier 2 (Transformation) reference implementation of the [AI-Accelerated Enterprise Engineering Framework (AEEF)](https://aeef.ai). It provides a complete, runnable codebase demonstrating how to implement AEEF standards PRD-STD-001 through PRD-STD-009 across TypeScript, Python, and Go.

## What's Included

| Component | Description |
|---|---|
| **Full CI pipelines** | Lint, typecheck, test (with coverage thresholds), SAST, SCA, license check, secret detection, schema validation, mutation testing |
| **Agent SDLC** | 4-agent registry, contracts, handoff templates, role prompts |
| **Quality gates** | Gate definitions with thresholds aligned to PRD-STD-007 |
| **Expanded Semgrep rules** | 10+ rules per stack covering OWASP Top 10 + AI-specific patterns |
| **Provenance generation** | Scripts to create AI provenance records (PRD-STD-005) |
| **KPI collection** | Scripts to gather metrics for the AEEF KPI dashboard |
| **Schema validation** | CI step to validate JSON artifacts against AEEF schemas |
| **Mutation testing** | Stryker (TS), mutmut (Python), go-mutesting (Go) |
| **Policies** | Acceptable use, incident response, code review checklist |
| **Phase checklists** | Month-by-month transformation rollout guides |
| **Feature-complete apps** | Express, FastAPI, and Chi CRUD APIs with full test suites |

Additional adaptation assets for external orchestrators:

- MCP-required / A2A-progressive guidance: `shared/docs/adaptation/mcp-a2a-adaptation.md`
- Extended orchestration schemas: `hook-contract`, `gate-decision`, `run-ledger-entry`

## Repository Structure

```
aeef-transform/
├── shared/                          # Stack-agnostic governance
│   ├── schemas/                     # JSON schemas (provenance, KPI, remediation, agent contract, handoff)
│   ├── agent-sdlc/                  # Agent registry, contracts, handoffs, prompts
│   ├── policies/                    # Acceptable use, incident response, code review
│   ├── quality-gates/               # Gate definitions with thresholds
│   ├── checklists/                  # Phase 1–3 rollout checklists
│   └── docs/decisions/              # Architecture decision records
├── stacks/
│   ├── typescript/                  # Express.js + Vitest + ESLint + Stryker
│   ├── python/                      # FastAPI + pytest + ruff + mutmut
│   └── go/                          # Chi v5 + go test + golangci-lint + go-mutesting
└── README.md
```

## Quick Start

### Choose Your Stack

**TypeScript:**
```bash
cd stacks/typescript
bash scripts/setup.sh
```

**Python:**
```bash
cd stacks/python
bash scripts/setup.sh
```

**Go:**
```bash
cd stacks/go
bash scripts/setup.sh
```

Each setup script installs dependencies, runs linting, type checking, and tests. See the stack-specific README (CLAUDE.md) for all available commands.

## Standards Coverage

| Standard | Status | Implementation |
|---|---|---|
| PRD-STD-001: Prompt Engineering | Enforced | CLAUDE.md, .cursorrules per stack |
| PRD-STD-002: Code Review | Enforced | PR template, AI code review checklist |
| PRD-STD-003: Testing | Enforced | 80% coverage thresholds, mutation testing |
| PRD-STD-004: Security Scanning | Enforced | Semgrep (10+ rules), GitLeaks, Bandit (Python) |
| PRD-STD-005: Documentation | Enforced | Provenance records, schema validation |
| PRD-STD-006: Performance | Partial | Baseline metrics in KPI collector |
| PRD-STD-007: Quality Gates | Enforced | Full gate definitions with thresholds |
| PRD-STD-008: Dependency Compliance | Enforced | SCA scan, license check, new-dep alerts |
| PRD-STD-009: Agent Governance | Enforced | 4-agent registry, contracts, handoffs |

## Agent SDLC Workflow

```
product-agent → developer-agent → qa-agent → human approver
                                      ↑
                              security-agent
```

Each agent has:
- A **contract** defining allowed inputs/outputs and forbidden actions
- A **prompt** scoping its role and responsibilities
- **Handoff templates** for agent-to-agent transitions
- **Escalation triggers** for human review

## Transformation Timeline

| Phase | Months | Focus |
|---|---|---|
| **Foundation** | 1–2 | AI tool setup, CI/CD baseline, agent bootstrap, metrics baseline |
| **Integration** | 3–4 | Quality gate expansion, agent maturity, metrics pipeline, process hardening |
| **Optimization** | 5–6 | Workflow optimization, compliance maturity, knowledge transfer, production readiness |

See `shared/checklists/` for detailed phase checklists.

## Maturity Target

This tier targets **AEEF Maturity Level 3–4** (Defined → Managed). For Level 4–5 (Managed → AI-First), see the [Production Tier](https://github.com/BalrogEG/aeef-production).

## Related Resources

- [AEEF Standards](https://aeef.ai) — Full framework documentation
- [Quick Start Tier](https://github.com/BalrogEG/aeef-quickstart) — 30-minute setup (Tier 1)
- [Production Tier](https://github.com/BalrogEG/aeef-production) — Enterprise platform (Tier 3)
- [Config Packs](https://github.com/BalrogEG/aeef-config-packs) — Standalone drop-in configs
- [Transformation Docs](https://aeef.ai/reference-implementations/transform/) — Tier 2 documentation

## License

Apache 2.0 — See [LICENSE](LICENSE)
