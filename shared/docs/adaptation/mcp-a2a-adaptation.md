# MCP Required / A2A Progressive Adaptation (Tier 2)

This Tier 2 reference implementation supports external orchestration adaptation.

## Policy

- MCP required for tool-facing contract integrations.
- A2A progressive for cross-runtime and cross-vendor workflows.

## Schema assets

- `shared/schemas/hook-contract.schema.json`
- `shared/schemas/gate-decision.schema.json`
- `shared/schemas/run-ledger-entry.schema.json`

## Recommended enforcement

1. Validate all orchestration artifacts against shared schemas.
2. Require `skill-id` and `skill-version` in run-ledger records.
3. Gate promotion on standardized `GateDecision` artifacts.
