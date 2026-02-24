"""Item CRUD endpoints."""

from fastapi import APIRouter, HTTPException

from app.models import CreateItemRequest, UpdateItemRequest, Item
from app.services.item_service import ItemService

router = APIRouter()
service = ItemService()


@router.get("/")
async def list_items() -> dict[str, object]:
    """List all items."""
    items = service.get_all()
    return {"data": [item.model_dump() for item in items], "count": len(items)}


@router.get("/{item_id}")
async def get_item(item_id: str) -> dict[str, object]:
    """Get a single item by ID."""
    item = service.get_by_id(item_id)
    if item is None:
        raise HTTPException(status_code=404, detail="Item not found")
    return {"data": item.model_dump()}


@router.post("/", status_code=201)
async def create_item(body: CreateItemRequest) -> dict[str, object]:
    """Create a new item."""
    item = service.create(body)
    return {"data": item.model_dump()}


@router.put("/{item_id}")
async def update_item(item_id: str, body: UpdateItemRequest) -> dict[str, object]:
    """Update an existing item."""
    item = service.update(item_id, body)
    if item is None:
        raise HTTPException(status_code=404, detail="Item not found")
    return {"data": item.model_dump()}


@router.delete("/{item_id}", status_code=204)
async def delete_item(item_id: str) -> None:
    """Delete an item."""
    deleted = service.delete(item_id)
    if not deleted:
        raise HTTPException(status_code=404, detail="Item not found")
