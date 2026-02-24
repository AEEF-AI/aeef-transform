#!/usr/bin/env bash
set -euo pipefail

echo "=========================================="
echo "  AEEF Tier 2 — Python Setup"
echo "=========================================="
echo ""

# Check prerequisites
command -v python3 >/dev/null 2>&1 || { echo "Error: Python 3.12+ is required"; exit 1; }

PY_VERSION=$(python3 -c 'import sys; print(sys.version_info.minor)')
if [ "$PY_VERSION" -lt 12 ]; then
  echo "Warning: Python 3.12+ recommended. Found: $(python3 --version)"
fi

echo "1. Creating virtual environment..."
python3 -m venv .venv
source .venv/bin/activate

echo ""
echo "2. Installing dependencies..."
pip install -e ".[dev]"

echo ""
echo "3. Running linter..."
ruff check . || echo "  (Lint issues found — review above)"

echo ""
echo "4. Running type check..."
mypy app/ || echo "  (Type check issues found — review above)"

echo ""
echo "5. Running tests..."
pytest || echo "  (Test issues found — review above)"

echo ""
echo "6. Setting up pre-commit hooks..."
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
echo "  source .venv/bin/activate  — Activate virtual environment"
echo "  uvicorn app.main:app --reload — Start development server"
echo "  pytest                     — Run tests with coverage"
echo "  mutmut run                 — Run mutation testing"
echo "  ruff check .               — Run linter"
echo "  mypy app/                  — Type check"
echo "  bandit -r app/             — Run Bandit security scan"
echo "  python scripts/validate_schemas.py  — Validate JSON schemas"
echo "  python scripts/generate_provenance.py — Create provenance record"
echo "  python scripts/collect_kpi.py — Collect KPI metrics"
