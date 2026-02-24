# CLAUDE.md — AEEF Transformation Tier (TypeScript)

## Project Context
This is an AEEF Tier 2 (Transformation) TypeScript reference implementation using Express.js, enforcing PRD-STD-001 through PRD-STD-009.

## Stack
- Runtime: Node.js 22 LTS
- Framework: Express 4.x
- Language: TypeScript 5.x (strict mode)
- Testing: Vitest + c8 coverage
- Linting: ESLint (flat config) + Prettier
- SAST: Semgrep
- SCA: npm audit + Trivy

## Mandatory Rules
1. Never commit secrets, API keys, or credentials
2. All functions must have TypeScript types — no `any` unless justified
3. Use parameterized queries — never string-concatenate SQL
4. All new code must have tests (80% line coverage minimum)
5. Do not use deprecated crypto (MD5, SHA1)
6. All new dependencies must be justified in PR description
7. Run `npm run lint && npm run typecheck && npm test` before suggesting changes
8. Follow existing code patterns in src/

## Architecture
- `src/` — Application source code
- `src/middleware/` — Express middleware (rate limiter, auth, logging)
- `src/routes/` — Route handlers
- `src/services/` — Business logic
- `src/utils/` — Shared utilities
- `tests/` — Test files (mirror src/ structure)
- `scripts/` — Tooling scripts (provenance, KPI, schema validation)

## AI Agent Integration
- Agent contracts: `../../shared/agent-sdlc/contracts/`
- Handoff templates: `../../shared/agent-sdlc/handoffs/`
- Always create provenance records for generated code: `npm run provenance:generate`
- Validate schemas before commit: `npm run schema:validate`

## Quality Gates
All PRs must pass: lint → typecheck → test (80% coverage) → SAST → SCA → license → schema validation
