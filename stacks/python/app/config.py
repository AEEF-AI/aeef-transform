"""Application configuration using pydantic-settings."""

from functools import lru_cache

from pydantic_settings import BaseSettings


class Settings(BaseSettings):
    """Application settings loaded from environment variables."""

    app_name: str = "aeef-transform-python"
    debug: bool = False
    log_level: str = "INFO"
    cors_origins: list[str] = ["*"]
    rate_limit_max_requests: int = 100
    rate_limit_window_seconds: int = 900

    model_config = {"env_prefix": "APP_"}


@lru_cache
def get_settings() -> Settings:
    """Get cached application settings."""
    return Settings()
