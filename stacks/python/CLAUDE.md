# CLAUDE.md — AEEF Transformation Tier (Python)

## Project Context
This is an AEEF Tier 2 (Transformation) Python reference implementation using FastAPI, enforcing PRD-STD-001 through PRD-STD-009.

## Stack
- Runtime: Python 3.12+
- Framework: FastAPI 0.115+
- Linting: ruff
- Type Checking: mypy (strict)
- Testing: pytest + pytest-cov
- Mutation Testing: mutmut
- SAST: Semgrep + Bandit
- SCA: pip-audit + Trivy

## Mandatory Rules
1. Never commit secrets, API keys, or credentials
2. All functions must have type annotations
3. Use parameterized queries — never f-string or format SQL
4. All new code must have tests (80% line coverage minimum)
5. Do not use deprecated crypto (MD5, SHA1)
6. All new dependencies must be justified in PR description
7. Run `ruff check . && mypy . && pytest` before suggesting changes
8. Follow existing code patterns in app/

## Architecture
- `app/` — Application source code
- `app/middleware/` — FastAPI middleware (rate limiter, logging)
- `app/routes/` — Route handlers
- `app/services/` — Business logic
- `app/utils/` — Shared utilities
- `tests/` — Test files
- `scripts/` — Tooling scripts (provenance, KPI, schema validation)

## AI Agent Integration
- Agent contracts: `../../shared/agent-sdlc/contracts/`
- Handoff templates: `../../shared/agent-sdlc/handoffs/`
- Always create provenance records for generated code
- Validate schemas before commit

## Quality Gates
All PRs must pass: ruff → mypy → pytest (80% coverage) → SAST → SCA → license → schema validation
