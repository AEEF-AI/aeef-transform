# AI Incident Response Procedure

**Version:** 1.0.0
**Scope:** Incidents involving AI-generated code, AI tool misuse, or AI agent failures

## Severity Classification

| Severity | Definition | Response Time |
|---|---|---|
| SEV-1 (Critical) | AI-generated vulnerability exploited in production; data breach via AI tool | 15 minutes |
| SEV-2 (High) | AI-generated vulnerability in production (not yet exploited); agent contract violation with data exposure risk | 1 hour |
| SEV-3 (Medium) | AI-generated code defect in production; agent exceeding contract boundaries | 4 hours |
| SEV-4 (Low) | AI tool policy violation; non-critical AI-generated bug caught pre-production | 24 hours |

## Response Procedure

### 1. Detection & Triage (0–15 min)
- Identify the incident source (AI tool, agent, generated code)
- Classify severity per table above
- Assign incident commander
- Create incident channel/ticket

### 2. Containment (15 min – 1 hour)
- Revert AI-generated changes if in production
- Disable affected AI agent if contract violation
- Block affected AI tool access if data leak
- Preserve evidence (prompts, outputs, logs)

### 3. Investigation (1–24 hours)
- Trace AI provenance records for affected code
- Review agent contract and handoff artifacts
- Identify root cause (prompt issue, model hallucination, missing guardrail)
- Assess blast radius

### 4. Remediation (1–7 days)
- Fix vulnerability or defect
- Update agent contracts/prompts to prevent recurrence
- Add new scanning rules if gap identified
- Update CLAUDE.md or AI tool configs if needed

### 5. Post-Incident Review (within 5 business days)
- Conduct blameless post-mortem
- Document lessons learned
- Update this procedure if needed
- Update KPI dashboard with incident metrics

## Escalation Path

1. On-call engineer → 2. Tech lead → 3. Security champion → 4. Engineering manager → 5. CTO

## Evidence Preservation

For every AI incident, preserve:
- AI tool prompts and responses (if available)
- Provenance records
- Agent run artifacts
- CI/CD pipeline logs
- Security scan results
