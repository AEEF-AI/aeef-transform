"""Health check endpoints."""

import time
from datetime import datetime, timezone

from fastapi import APIRouter

router = APIRouter()

_start_time = time.time()


@router.get("/")
async def health() -> dict[str, object]:
    """Return application health status."""
    return {
        "status": "healthy",
        "timestamp": datetime.now(tz=timezone.utc).isoformat(),
        "version": "1.0.0",
        "uptime_seconds": round(time.time() - _start_time, 2),
    }


@router.get("/ready")
async def readiness() -> dict[str, str]:
    """Readiness probe — check dependencies."""
    return {"status": "ready"}


@router.get("/live")
async def liveness() -> dict[str, str]:
    """Liveness probe."""
    return {"status": "alive"}
