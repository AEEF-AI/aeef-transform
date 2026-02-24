# Phase 1: Foundation (Months 1–2)

## Objective
Establish AI governance baseline with scanning, disclosure, and basic agent setup.

## Checklist

### Week 1–2: Environment Setup
- [ ] Install and configure AI coding tools (Copilot, Cursor, Claude)
- [ ] Deploy CLAUDE.md to all active repositories
- [ ] Configure .cursorrules with project-specific constraints
- [ ] Set up VS Code recommended extensions

### Week 3–4: CI/CD Foundation
- [ ] Enable SAST scanning (Semgrep) on all PRs
- [ ] Enable secret detection (GitLeaks) as pre-commit hook
- [ ] Enable dependency scanning (npm audit / pip-audit / govulncheck)
- [ ] Deploy PR template with AI disclosure fields
- [ ] Set up branch protection rules (require reviews, require CI pass)

### Week 5–6: Agent SDLC Bootstrap
- [ ] Create agent registry with initial 4 agents
- [ ] Write agent contracts for product, developer, QA, security
- [ ] Create handoff templates
- [ ] Write role-specific prompts
- [ ] Test one feature through full agent workflow

### Week 7–8: Metrics Baseline
- [ ] Record baseline KPI measurements
- [ ] Set up KPI collection script
- [ ] Establish vulnerability SLA tracking
- [ ] Schedule biweekly governance review

## Exit Criteria
- All PRs pass SAST + secret detection + dependency scan
- PR template is deployed and enforced
- Agent registry exists with 4 active agents
- Baseline KPI snapshot recorded

## Standards Addressed
PRD-STD-001, PRD-STD-002, PRD-STD-004, PRD-STD-008, PRD-STD-009
