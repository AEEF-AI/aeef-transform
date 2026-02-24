# ADR-001: Monorepo Per Tier Architecture

## Status
Accepted

## Context
We need to organize reference implementations across three technology stacks (TypeScript, Python, Go) and three maturity tiers (Quick Start, Transformation, Production).

## Decision
Use a monorepo-per-tier structure with `shared/` for stack-agnostic governance and `stacks/` for stack-specific code.

## Rationale
- Governance artifacts (schemas, policies, contracts) are versioned alongside the code that enforces them
- Avoids duplicating shared configs across 9+ repositories
- Teams can clone one repo and get everything for their tier
- Progressive enhancement: Tier 2 builds on Tier 1 patterns

## Consequences
- Larger repos than single-stack alternatives
- CI must be configured per-stack within the monorepo
- Stack-specific changes don't affect other stacks
