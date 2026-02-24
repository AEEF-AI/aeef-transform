# ADR-002: Four-Agent Baseline for Transformation Tier

## Status
Accepted

## Context
AEEF defines up to 11 agent roles for the full production tier. The transformation tier needs enough agents to demonstrate governance without overwhelming small/medium teams.

## Decision
Start with 4 agents: product, developer, QA, and security. These cover the critical path from requirements through secure delivery.

## Rationale
- Covers the minimum SDLC lifecycle (define → build → test → secure)
- Matches PRD-STD-009 requirements for agent identity, contracts, and handoffs
- Additional agents (architect, compliance, platform, etc.) are added in the production tier
- Four agents are manageable for teams of 5–20 engineers

## Consequences
- Some SDLC phases (architecture review, compliance sign-off) rely on human-only workflows
- Teams ready for more agents can reference the production tier
