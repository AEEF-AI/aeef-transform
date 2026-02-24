#!/usr/bin/env bash
set -euo pipefail

echo "=========================================="
echo "  AEEF Tier 2 — Go Setup"
echo "=========================================="
echo ""

# Check prerequisites
command -v go >/dev/null 2>&1 || { echo "Error: Go 1.23+ is required"; exit 1; }

GO_VERSION=$(go version | grep -oP '\d+\.\d+' | head -1)
echo "Go version: ${GO_VERSION}"

echo ""
echo "1. Downloading dependencies..."
go mod download

echo ""
echo "2. Running vet..."
go vet ./... || echo "  (Vet issues found — review above)"

echo ""
echo "3. Running tests..."
go test -race -cover ./... || echo "  (Test issues found — review above)"

echo ""
echo "4. Installing golangci-lint..."
if ! command -v golangci-lint >/dev/null 2>&1; then
  go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
fi

echo ""
echo "5. Running linter..."
golangci-lint run || echo "  (Lint issues found — review above)"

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
echo "  go run cmd/server/main.go   — Start development server"
echo "  go test -race ./...         — Run tests with race detection"
echo "  golangci-lint run           — Run linter"
echo "  go vet ./...                — Run vet"
echo "  go run scripts/validate_schemas.go — Validate JSON schemas"
echo "  go run scripts/generate_provenance.go — Create provenance record"
echo "  go run scripts/collect_kpi.go — Collect KPI metrics"
