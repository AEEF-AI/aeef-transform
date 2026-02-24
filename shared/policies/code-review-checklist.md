# AI Code Review Checklist

Use this checklist for every PR containing AI-generated or AI-assisted code.

## PR Metadata
- [ ] AI-Usage field is filled (Generated / Assisted / Reviewed / None)
- [ ] AI-Prompt-Ref links to prompt template or session
- [ ] Agent-IDs listed (if agent-generated)
- [ ] AI-Risk-Notes documents known limitations

## Code Quality (PRD-STD-002)
- [ ] Code follows existing patterns and conventions
- [ ] No unnecessary complexity or over-engineering
- [ ] Variable and function names are meaningful
- [ ] No dead code or commented-out blocks
- [ ] Error handling is appropriate (not excessive, not missing)

## Security (PRD-STD-004)
- [ ] No hardcoded secrets or credentials
- [ ] Input validation present for external inputs
- [ ] SQL queries use parameterization
- [ ] No deprecated crypto algorithms (MD5, SHA1)
- [ ] SAST scan passed with no Critical/High findings
- [ ] No hallucinated security functions (verify imports exist)

## Dependencies (PRD-STD-008)
- [ ] New dependencies justified and documented
- [ ] No prohibited licenses (GPL, AGPL, SSPL)
- [ ] Dependency versions pinned
- [ ] SCA scan clean (no critical vulnerabilities)

## Testing (PRD-STD-003)
- [ ] Tests cover happy path and error cases
- [ ] Coverage threshold met (80% line coverage)
- [ ] No test logic that just mirrors implementation
- [ ] Edge cases considered

## AI-Specific Checks
- [ ] No hallucinated API calls (verify all imports exist)
- [ ] No deprecated APIs from older training data
- [ ] Suggested patterns match current framework version
- [ ] AI-generated comments are accurate (not fabricated)
- [ ] No phantom dependencies (packages that don't exist)
