"""Item business logic service."""

import uuid
from datetime import datetime, timezone

from app.models import CreateItemRequest, Item, UpdateItemRequest


class ItemService:
    """In-memory item storage and operations."""

    def __init__(self) -> None:
        self._items: dict[str, Item] = {}

    def get_all(self) -> list[Item]:
        """Return all items."""
        return list(self._items.values())

    def get_by_id(self, item_id: str) -> Item | None:
        """Return item by ID or None."""
        return self._items.get(item_id)

    def create(self, data: CreateItemRequest) -> Item:
        """Create a new item."""
        now = datetime.now(tz=timezone.utc)
        item = Item(
            id=str(uuid.uuid4()),
            name=data.name,
            description=data.description,
            created_at=now,
            updated_at=now,
        )
        self._items[item.id] = item
        return item

    def update(self, item_id: str, data: UpdateItemRequest) -> Item | None:
        """Update an existing item. Returns None if not found."""
        existing = self._items.get(item_id)
        if existing is None:
            return None

        update_data = data.model_dump(exclude_unset=True)
        update_data["updated_at"] = datetime.now(tz=timezone.utc)

        updated = existing.model_copy(update=update_data)
        self._items[item_id] = updated
        return updated

    def delete(self, item_id: str) -> bool:
        """Delete an item. Returns True if deleted."""
        if item_id not in self._items:
            return False
        del self._items[item_id]
        return True
