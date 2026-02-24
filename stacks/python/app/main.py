"""FastAPI application factory."""

from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware

from app.middleware.rate_limiter import RateLimiterMiddleware
from app.middleware.request_id import RequestIdMiddleware
from app.routes.health import router as health_router
from app.routes.items import router as items_router
from app.config import get_settings


def create_app() -> FastAPI:
    """Create and configure the FastAPI application."""
    settings = get_settings()

    app = FastAPI(
        title="AEEF Transform — Python",
        version="1.0.0",
        description="AEEF Tier 2 Transformation Reference Implementation",
    )

    # Middleware (order matters — last added runs first)
    app.add_middleware(
        CORSMiddleware,
        allow_origins=settings.cors_origins,
        allow_methods=["*"],
        allow_headers=["*"],
    )
    app.add_middleware(RateLimiterMiddleware, max_requests=100, window_seconds=900)
    app.add_middleware(RequestIdMiddleware)

    # Routes
    app.include_router(health_router, prefix="/health", tags=["health"])
    app.include_router(items_router, prefix="/api/items", tags=["items"])

    return app


app = create_app()
