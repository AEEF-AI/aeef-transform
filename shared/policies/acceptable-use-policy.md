# AI Acceptable Use Policy

**Version:** 1.0.0
**Effective Date:** [INSERT DATE]
**Scope:** All engineering teams using AI-assisted development tools

## Purpose

This policy establishes boundaries for the responsible use of AI coding assistants, code generators, and autonomous agents within the organization, aligned with AEEF standards PRD-STD-001 through PRD-STD-009.

## Approved AI Tools

| Tool | Approved Use | Restrictions |
|---|---|---|
| GitHub Copilot | Code completion, test generation | No confidential data in prompts |
| Claude / ChatGPT | Architecture discussion, code review | No production secrets; no customer data |
| Cursor | IDE-integrated AI assistance | Project-specific CLAUDE.md rules apply |
| Custom agents | Per agent contract definitions | Must be registered in agent registry |

## Mandatory Requirements

1. **Disclosure:** All AI-generated or AI-assisted code must be disclosed in PR metadata (AI-Usage field).
2. **Human review:** Every AI-generated change requires human review before merge (PRD-STD-002).
3. **Security scanning:** All AI-generated code must pass SAST, SCA, and secret detection (PRD-STD-004).
4. **Provenance:** High-risk AI-generated code requires a provenance record (PRD-STD-005).
5. **Agent governance:** Autonomous agents must have registered contracts (PRD-STD-009).

## Prohibited Uses

- Submitting confidential, PII, or restricted data to external AI services
- Using AI to generate authentication, cryptography, or access control without expert review
- Allowing AI agents to merge code without human approval
- Disabling security scanning or quality gates for AI-generated code
- Using AI-generated code without understanding what it does

## Data Classification

| Classification | AI Tool Usage |
|---|---|
| Public | Any approved tool |
| Internal | Approved tools with audit logging |
| Confidential | On-premise/private AI tools only |
| Restricted | No AI tool usage permitted |

## Incident Reporting

Report any AI-related security incident immediately:
1. AI tool data leak → Security team + DPO within 1 hour
2. AI-generated vulnerability in production → Incident response process
3. Unauthorized AI tool usage → Engineering manager within 24 hours

## Review Cadence

This policy is reviewed quarterly and updated as tools and standards evolve.
