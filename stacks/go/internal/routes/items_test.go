package routes

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/aeef-ai/aeef-transform-go/internal/services"
)

func newTestRouter() http.Handler {
	r := chi.NewRouter()
	svc := services.NewItemService()
	handler := NewItemHandler(svc)
	r.Route("/api/items", handler.Routes)
	return r
}

func TestListEmpty(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/items/", nil)
	w := httptest.NewRecorder()
	newTestRouter().ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var body map[string]any
	json.Unmarshal(w.Body.Bytes(), &body)
	if body["count"].(float64) != 0 {
		t.Fatal("expected count 0")
	}
}

func TestCreateItem(t *testing.T) {
	router := newTestRouter()
	body := `{"name": "Test Item", "description": "A test item"}`

	req := httptest.NewRequest(http.MethodPost, "/api/items/", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]any
	json.Unmarshal(w.Body.Bytes(), &resp)
	data := resp["data"].(map[string]any)
	if data["name"] != "Test Item" {
		t.Fatalf("expected Test Item, got %v", data["name"])
	}
}

func TestCreateItemMissingName(t *testing.T) {
	body := `{"description": "No name"}`
	req := httptest.NewRequest(http.MethodPost, "/api/items/", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	newTestRouter().ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestGetItemNotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/items/nonexistent", nil)
	w := httptest.NewRecorder()
	newTestRouter().ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestDeleteItemNotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/api/items/nonexistent", nil)
	w := httptest.NewRecorder()
	newTestRouter().ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestCreateAndGetItem(t *testing.T) {
	router := newTestRouter()

	// Create.
	createBody := `{"name": "Find Me", "description": "Findable"}`
	createReq := httptest.NewRequest(http.MethodPost, "/api/items/", bytes.NewBufferString(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	router.ServeHTTP(createW, createReq)

	var createResp map[string]any
	json.Unmarshal(createW.Body.Bytes(), &createResp)
	id := createResp["data"].(map[string]any)["id"].(string)

	// Get.
	getReq := httptest.NewRequest(http.MethodGet, "/api/items/"+id, nil)
	getW := httptest.NewRecorder()
	router.ServeHTTP(getW, getReq)

	if getW.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", getW.Code)
	}

	var getResp map[string]any
	json.Unmarshal(getW.Body.Bytes(), &getResp)
	data := getResp["data"].(map[string]any)
	if data["name"] != "Find Me" {
		t.Fatalf("expected Find Me, got %v", data["name"])
	}
}

func TestCreateUpdateDelete(t *testing.T) {
	router := newTestRouter()

	// Create.
	createBody := `{"name": "Original", "description": "Original desc"}`
	createReq := httptest.NewRequest(http.MethodPost, "/api/items/", bytes.NewBufferString(createBody))
	createReq.Header.Set("Content-Type", "application/json")
	createW := httptest.NewRecorder()
	router.ServeHTTP(createW, createReq)

	var createResp map[string]any
	json.Unmarshal(createW.Body.Bytes(), &createResp)
	id := createResp["data"].(map[string]any)["id"].(string)

	// Update.
	updateBody := `{"name": "Updated"}`
	updateReq := httptest.NewRequest(http.MethodPut, "/api/items/"+id, bytes.NewBufferString(updateBody))
	updateReq.Header.Set("Content-Type", "application/json")
	updateW := httptest.NewRecorder()
	router.ServeHTTP(updateW, updateReq)

	if updateW.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", updateW.Code)
	}

	// Delete.
	deleteReq := httptest.NewRequest(http.MethodDelete, "/api/items/"+id, nil)
	deleteW := httptest.NewRecorder()
	router.ServeHTTP(deleteW, deleteReq)

	if deleteW.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", deleteW.Code)
	}

	// Confirm gone.
	getReq := httptest.NewRequest(http.MethodGet, "/api/items/"+id, nil)
	getW := httptest.NewRecorder()
	router.ServeHTTP(getW, getReq)
	if getW.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", getW.Code)
	}
}
