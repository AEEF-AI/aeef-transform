#!/usr/bin/env python3
"""KPI data collector.

Gathers key metrics for the AEEF KPI Dashboard.
Outputs a JSON payload matching kpi-dashboard.schema.json.
Required by Pillar 4: Measurement & Metrics.
"""

import json
import subprocess
from datetime import datetime, timezone
from pathlib import Path

ARTIFACTS_DIR = Path(__file__).resolve().parent.parent / "artifacts" / "kpi"


def run_command(cmd: list[str]) -> str | None:
    """Run a command and return stdout, or None on failure."""
    try:
        result = subprocess.run(
            cmd,
            capture_output=True,
            text=True,
            timeout=30,
            check=False,
        )
        return result.stdout.strip() if result.returncode == 0 else None
    except (subprocess.TimeoutExpired, FileNotFoundError):
        return None


def get_vulnerability_count() -> dict[str, int]:
    """Get vulnerability counts from pip-audit."""
    result = run_command(["pip-audit", "--format=json", "--desc"])
    if result is None:
        return {"critical": 0, "incidents": 0}

    try:
        vulns = json.loads(result)
        critical = sum(1 for v in vulns if v.get("fix_versions"))
        return {"critical": critical, "incidents": len(vulns)}
    except (json.JSONDecodeError, TypeError):
        return {"critical": 0, "incidents": 0}


def main() -> None:
    """Collect and save KPI data."""
    print("AEEF KPI Data Collection")
    print("========================\n")

    vulns = get_vulnerability_count()
    snapshot_date = datetime.now(tz=timezone.utc).strftime("%Y-%m-%d")

    kpi_payload = {
        "snapshot_date": snapshot_date,
        "productivity": {
            "idea_to_prototype_days": 0,
            "pr_cycle_time_hours": 0,
            "deployment_frequency_per_week": 0,
        },
        "risk": {
            "ai_related_incidents": vulns["incidents"],
            "critical_vulnerabilities": vulns["critical"],
            "ai_defect_escape_rate": 0,
        },
        "financial": {
            "cost_per_feature": 0,
            "engineering_hours_saved": 0,
            "estimated_roi": 0,
        },
    }

    ARTIFACTS_DIR.mkdir(parents=True, exist_ok=True)
    filepath = ARTIFACTS_DIR / f"kpi-{snapshot_date}.json"

    with open(filepath, "w") as f:
        json.dump(kpi_payload, f, indent=2)

    print(f"KPI snapshot saved: {filepath}")
    print(json.dumps(kpi_payload, indent=2))


if __name__ == "__main__":
    main()
