"""Tests for ItemService."""

from app.models import CreateItemRequest, UpdateItemRequest
from app.services.item_service import ItemService


def test_create_item() -> None:
    service = ItemService()
    item = service.create(CreateItemRequest(name="Test", description="Desc"))
    assert item.id
    assert item.name == "Test"
    assert item.description == "Desc"
    assert item.status.value == "active"


def test_get_all_empty() -> None:
    service = ItemService()
    assert service.get_all() == []


def test_get_all_returns_items() -> None:
    service = ItemService()
    service.create(CreateItemRequest(name="A", description="First"))
    service.create(CreateItemRequest(name="B", description="Second"))
    assert len(service.get_all()) == 2


def test_get_by_id_not_found() -> None:
    service = ItemService()
    assert service.get_by_id("nonexistent") is None


def test_get_by_id_returns_item() -> None:
    service = ItemService()
    created = service.create(CreateItemRequest(name="Find", description="Me"))
    found = service.get_by_id(created.id)
    assert found is not None
    assert found.name == "Find"


def test_update_not_found() -> None:
    service = ItemService()
    assert service.update("nope", UpdateItemRequest(name="X")) is None


def test_update_name() -> None:
    service = ItemService()
    created = service.create(CreateItemRequest(name="Old", description="Desc"))
    updated = service.update(created.id, UpdateItemRequest(name="New"))
    assert updated is not None
    assert updated.name == "New"
    assert updated.description == "Desc"


def test_update_status() -> None:
    service = ItemService()
    created = service.create(CreateItemRequest(name="Status", description="Test"))
    updated = service.update(created.id, UpdateItemRequest(status="archived"))
    assert updated is not None
    assert updated.status.value == "archived"


def test_delete_not_found() -> None:
    service = ItemService()
    assert service.delete("nope") is False


def test_delete_existing() -> None:
    service = ItemService()
    created = service.create(CreateItemRequest(name="Bye", description="Gone"))
    assert service.delete(created.id) is True
    assert service.get_by_id(created.id) is None
