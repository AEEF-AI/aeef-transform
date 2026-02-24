"""Tests for rate limiter middleware."""

from fastapi.testclient import TestClient


def test_rate_limit_headers_present(client: TestClient) -> None:
    response = client.get("/health/")
    assert "x-ratelimit-limit" in response.headers
    assert "x-ratelimit-remaining" in response.headers


def test_rate_limit_remaining_decreases(client: TestClient) -> None:
    first = client.get("/health/")
    first_remaining = int(first.headers["x-ratelimit-remaining"])

    second = client.get("/health/")
    second_remaining = int(second.headers["x-ratelimit-remaining"])

    assert second_remaining < first_remaining
