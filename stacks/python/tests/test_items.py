"""Tests for item CRUD endpoints."""

from fastapi.testclient import TestClient


def test_list_items_empty(client: TestClient) -> None:
    response = client.get("/api/items/")
    assert response.status_code == 200
    data = response.json()
    assert data["data"] == []
    assert data["count"] == 0


def test_create_item(client: TestClient) -> None:
    response = client.post(
        "/api/items/",
        json={"name": "Test Item", "description": "A test item"},
    )
    assert response.status_code == 201
    data = response.json()["data"]
    assert data["name"] == "Test Item"
    assert data["status"] == "active"
    assert "id" in data


def test_create_item_missing_name(client: TestClient) -> None:
    response = client.post(
        "/api/items/",
        json={"description": "No name"},
    )
    assert response.status_code == 422


def test_create_item_empty_name(client: TestClient) -> None:
    response = client.post(
        "/api/items/",
        json={"name": "", "description": "Empty name"},
    )
    assert response.status_code == 422


def test_get_item_not_found(client: TestClient) -> None:
    response = client.get("/api/items/nonexistent")
    assert response.status_code == 404


def test_get_item_by_id(client: TestClient) -> None:
    create = client.post(
        "/api/items/",
        json={"name": "Find Me", "description": "Findable"},
    )
    item_id = create.json()["data"]["id"]

    response = client.get(f"/api/items/{item_id}")
    assert response.status_code == 200
    assert response.json()["data"]["name"] == "Find Me"


def test_update_item(client: TestClient) -> None:
    create = client.post(
        "/api/items/",
        json={"name": "Original", "description": "Original desc"},
    )
    item_id = create.json()["data"]["id"]

    response = client.put(
        f"/api/items/{item_id}",
        json={"name": "Updated"},
    )
    assert response.status_code == 200
    assert response.json()["data"]["name"] == "Updated"


def test_update_item_not_found(client: TestClient) -> None:
    response = client.put(
        "/api/items/nonexistent",
        json={"name": "Nope"},
    )
    assert response.status_code == 404


def test_update_item_status(client: TestClient) -> None:
    create = client.post(
        "/api/items/",
        json={"name": "Status", "description": "Test"},
    )
    item_id = create.json()["data"]["id"]

    response = client.put(
        f"/api/items/{item_id}",
        json={"status": "archived"},
    )
    assert response.status_code == 200
    assert response.json()["data"]["status"] == "archived"


def test_update_item_invalid_status(client: TestClient) -> None:
    create = client.post(
        "/api/items/",
        json={"name": "Invalid", "description": "Test"},
    )
    item_id = create.json()["data"]["id"]

    response = client.put(
        f"/api/items/{item_id}",
        json={"status": "deleted"},
    )
    assert response.status_code == 422


def test_delete_item(client: TestClient) -> None:
    create = client.post(
        "/api/items/",
        json={"name": "Delete Me", "description": "Gone soon"},
    )
    item_id = create.json()["data"]["id"]

    response = client.delete(f"/api/items/{item_id}")
    assert response.status_code == 204

    get_response = client.get(f"/api/items/{item_id}")
    assert get_response.status_code == 404


def test_delete_item_not_found(client: TestClient) -> None:
    response = client.delete("/api/items/nonexistent")
    assert response.status_code == 404
