#!/usr/bin/env python3
"""Validate JSON artifacts against AEEF schemas.

Used in CI pipeline for PRD-STD-005 compliance.
"""

import json
import sys
from pathlib import Path

try:
    from jsonschema import validate, ValidationError
except ImportError:
    print("jsonschema not installed. Run: pip install jsonschema")
    sys.exit(1)

SCHEMA_DIR = Path(__file__).resolve().parent.parent.parent.parent / "shared" / "schemas"
ARTIFACTS_DIR = Path(__file__).resolve().parent.parent / "artifacts"


def load_schemas() -> dict[str, dict[str, object]]:
    """Load all JSON schemas from the shared directory."""
    schemas: dict[str, dict[str, object]] = {}
    if not SCHEMA_DIR.exists():
        print(f"  Warning: Schema directory not found: {SCHEMA_DIR}")
        return schemas

    for schema_file in SCHEMA_DIR.glob("*.schema.json"):
        name = schema_file.stem.replace(".schema", "")
        with open(schema_file) as f:
            schemas[name] = json.load(f)
        print(f"  Loaded schema: {name}")

    return schemas


def find_json_files(directory: Path) -> list[Path]:
    """Find all non-schema JSON files recursively."""
    if not directory.exists():
        return []
    return [
        f
        for f in directory.rglob("*.json")
        if not f.name.endswith(".schema.json")
    ]


def main() -> None:
    """Run schema validation."""
    print("AEEF Schema Validation")
    print("======================\n")

    print("Loading schemas...")
    schemas = load_schemas()

    if not schemas:
        print("No schemas found. Validation skipped.")
        sys.exit(0)

    print(f"\nLoaded {len(schemas)} schemas.\n")

    print("Scanning for artifacts...")
    json_files = find_json_files(ARTIFACTS_DIR)

    if not json_files:
        print("No JSON artifacts found to validate. OK.")
        sys.exit(0)

    has_errors = False
    for json_file in json_files:
        with open(json_file) as f:
            content = json.load(f)

        validated = False
        for name, schema in schemas.items():
            try:
                validate(instance=content, schema=schema)
                print(f"  ✓ {json_file} validates against {name}")
                validated = True
                break
            except ValidationError:
                continue

        if not validated:
            print(f"  ✗ {json_file}: Does not match any known schema")
            has_errors = True

    if has_errors:
        print("\nSchema validation FAILED.")
        sys.exit(1)
    else:
        print("\nAll artifacts valid.")


if __name__ == "__main__":
    main()
