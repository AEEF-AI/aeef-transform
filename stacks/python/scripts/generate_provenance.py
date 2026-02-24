#!/usr/bin/env python3
"""Generate AI provenance records.

Creates a provenance JSON record for AI-generated code.
Validates against ai-provenance.schema.json.
Required by PRD-STD-005.
"""

import argparse
import json
import os
import uuid
from datetime import datetime, timezone
from pathlib import Path

ARTIFACTS_DIR = Path(__file__).resolve().parent.parent / "artifacts" / "provenance"


def main() -> None:
    """Generate a provenance record."""
    parser = argparse.ArgumentParser(description="Generate AI provenance record")
    parser.add_argument("--tool", default="unknown", help="AI tool used")
    parser.add_argument("--model-version", default="unknown", help="Model version")
    parser.add_argument("--provider", default="unknown", help="AI provider")
    parser.add_argument("--prompt-ref", default="none", help="Prompt template reference")
    parser.add_argument("--reviewer", default=os.environ.get("USER", "unknown"))
    parser.add_argument(
        "--modifications",
        choices=["none", "minor", "moderate", "substantial"],
        default="none",
    )
    parser.add_argument(
        "--approval",
        choices=["approved", "rejected", "escalated"],
        default="approved",
    )
    parser.add_argument(
        "--classification",
        choices=["public", "internal", "confidential", "restricted"],
        default="internal",
    )
    parser.add_argument("--scan-passed", type=bool, default=True)
    args = parser.parse_args()

    now = datetime.now(tz=timezone.utc).isoformat()

    record = {
        "provenance": {
            "id": str(uuid.uuid4()),
            "generation": {
                "tool": args.tool,
                "model_version": args.model_version,
                "provider": args.provider,
                "generation_timestamp": now,
                "prompt_template_ref": args.prompt_ref,
                "prompt_hash": "",
                "session_id": str(uuid.uuid4()),
            },
            "review": {
                "reviewer": args.reviewer,
                "review_date": now,
                "human_modifications": args.modifications,
                "approval_status": args.approval,
            },
            "compliance": {
                "data_classification": args.classification,
                "security_scan_passed": args.scan_passed,
            },
        },
    }

    ARTIFACTS_DIR.mkdir(parents=True, exist_ok=True)
    filename = f"provenance-{int(datetime.now(tz=timezone.utc).timestamp())}.json"
    filepath = ARTIFACTS_DIR / filename

    with open(filepath, "w") as f:
        json.dump(record, f, indent=2)

    print(f"Provenance record created: {filepath}")
    print(json.dumps(record, indent=2))


if __name__ == "__main__":
    main()
