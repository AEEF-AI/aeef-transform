#!/usr/bin/env bash
set -euo pipefail

echo "=========================================="
echo "  AEEF Tier 2 — TypeScript Setup"
echo "=========================================="
echo ""

# Check prerequisites
command -v node >/dev/null 2>&1 || { echo "Error: Node.js is required (v22+)"; exit 1; }
command -v npm >/dev/null 2>&1 || { echo "Error: npm is required"; exit 1; }

NODE_VERSION=$(node -v | sed 's/v//' | cut -d. -f1)
if [ "$NODE_VERSION" -lt 22 ]; then
  echo "Warning: Node.js 22+ recommended. Found: $(node -v)"
fi

echo "1. Installing dependencies..."
npm install

echo ""
echo "2. Running type check..."
npm run typecheck || echo "  (Type check issues found — review above)"

echo ""
echo "3. Running linter..."
npm run lint || echo "  (Lint issues found — review above)"

echo ""
echo "4. Running tests..."
npm run test || echo "  (Test issues found — review above)"

echo ""
echo "5. Setting up pre-commit hooks..."
if command -v pre-commit >/dev/null 2>&1; then
  cp ../../shared/.pre-commit-config.yaml ../../.pre-commit-config.yaml 2>/dev/null || true
  pre-commit install 2>/dev/null || echo "  (pre-commit install skipped)"
else
  echo "  (pre-commit not installed — run: pip install pre-commit)"
fi

echo ""
echo "=========================================="
echo "  Setup complete!"
echo "=========================================="
echo ""
echo "Available commands:"
echo "  npm run dev            — Start development server"
echo "  npm run test           — Run tests with coverage"
echo "  npm run test:mutation  — Run mutation testing"
echo "  npm run lint           — Run linter"
echo "  npm run typecheck      — Type check"
echo "  npm run sast           — Run Semgrep security scan"
echo "  npm run schema:validate — Validate JSON schemas"
echo "  npm run provenance:generate — Create provenance record"
echo "  npm run kpi:collect    — Collect KPI metrics"
echo "  npm run ci:all         — Run full CI pipeline locally"
