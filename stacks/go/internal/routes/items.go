// Package routes contains HTTP route handlers.
package routes

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/aeef-ai/aeef-transform-go/internal/services"
)

// ItemHandler handles item-related HTTP requests.
type ItemHandler struct {
	service *services.ItemService
}

// NewItemHandler creates a new ItemHandler.
func NewItemHandler(service *services.ItemService) *ItemHandler {
	return &ItemHandler{service: service}
}

// Routes registers item routes on the given router.
func (h *ItemHandler) Routes(r chi.Router) {
	r.Get("/", h.List)
	r.Post("/", h.Create)
	r.Get("/{id}", h.Get)
	r.Put("/{id}", h.Update)
	r.Delete("/{id}", h.Delete)
}

// List returns all items.
func (h *ItemHandler) List(w http.ResponseWriter, _ *http.Request) {
	items := h.service.GetAll()
	writeJSON(w, http.StatusOK, map[string]any{
		"data":  items,
		"count": len(items),
	})
}

// Get returns a single item by ID.
func (h *ItemHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	item := h.service.GetByID(id)
	if item == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Item not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": item})
}

// Create adds a new item.
func (h *ItemHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input services.CreateItemInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON"})
		return
	}

	if errs := validateCreateItem(input); len(errs) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":   "Validation failed",
			"details": errs,
		})
		return
	}

	item := h.service.Create(input)
	writeJSON(w, http.StatusCreated, map[string]any{"data": item})
}

// Update modifies an existing item.
func (h *ItemHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var input services.UpdateItemInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON"})
		return
	}

	if errs := validateUpdateItem(input); len(errs) > 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":   "Validation failed",
			"details": errs,
		})
		return
	}

	item := h.service.Update(id, input)
	if item == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Item not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": item})
}

// Delete removes an item.
func (h *ItemHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !h.service.Delete(id) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Item not found"})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func validateCreateItem(input services.CreateItemInput) []string {
	var errs []string
	if strings.TrimSpace(input.Name) == "" {
		errs = append(errs, "name is required")
	} else if len(input.Name) > 255 {
		errs = append(errs, "name must be 255 characters or fewer")
	}
	if strings.TrimSpace(input.Description) == "" {
		errs = append(errs, "description is required")
	} else if len(input.Description) > 2000 {
		errs = append(errs, "description must be 2000 characters or fewer")
	}
	return errs
}

func validateUpdateItem(input services.UpdateItemInput) []string {
	var errs []string
	if input.Name != nil {
		if strings.TrimSpace(*input.Name) == "" {
			errs = append(errs, "name must be non-empty")
		} else if len(*input.Name) > 255 {
			errs = append(errs, "name must be 255 characters or fewer")
		}
	}
	if input.Status != nil {
		valid := map[string]bool{"active": true, "inactive": true, "archived": true}
		if !valid[*input.Status] {
			errs = append(errs, "status must be one of: active, inactive, archived")
		}
	}
	return errs
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
