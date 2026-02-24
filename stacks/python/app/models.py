"""Pydantic models for request/response validation."""

from datetime import datetime, timezone
from enum import Enum

from pydantic import BaseModel, Field


class ItemStatus(str, Enum):
    """Item status values."""

    ACTIVE = "active"
    INACTIVE = "inactive"
    ARCHIVED = "archived"


class CreateItemRequest(BaseModel):
    """Request body for creating an item."""

    name: str = Field(..., min_length=1, max_length=255)
    description: str = Field(..., max_length=2000)


class UpdateItemRequest(BaseModel):
    """Request body for updating an item."""

    name: str | None = Field(None, min_length=1, max_length=255)
    description: str | None = Field(None, max_length=2000)
    status: ItemStatus | None = None


class Item(BaseModel):
    """Item domain model."""

    id: str
    name: str
    description: str
    status: ItemStatus = ItemStatus.ACTIVE
    created_at: datetime = Field(default_factory=lambda: datetime.now(tz=timezone.utc))
    updated_at: datetime = Field(default_factory=lambda: datetime.now(tz=timezone.utc))
