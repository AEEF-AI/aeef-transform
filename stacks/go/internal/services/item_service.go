// Package services contains business logic.
package services

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

// Item represents an item in the system.
type Item struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// CreateItemInput holds data for creating an item.
type CreateItemInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// UpdateItemInput holds data for updating an item.
type UpdateItemInput struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	Status      *string `json:"status,omitempty"`
}

// ItemService manages item storage and operations.
type ItemService struct {
	mu    sync.RWMutex
	items map[string]*Item
}

// NewItemService creates a new ItemService.
func NewItemService() *ItemService {
	return &ItemService{
		items: make(map[string]*Item),
	}
}

// GetAll returns all items.
func (s *ItemService) GetAll() []*Item {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Item, 0, len(s.items))
	for _, item := range s.items {
		result = append(result, item)
	}
	return result
}

// GetByID returns an item by ID or nil if not found.
func (s *ItemService) GetByID(id string) *Item {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.items[id]
}

// Create adds a new item.
func (s *ItemService) Create(input CreateItemInput) *Item {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC().Format(time.RFC3339)
	item := &Item{
		ID:          uuid.New().String(),
		Name:        input.Name,
		Description: input.Description,
		Status:      "active",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	s.items[item.ID] = item
	return item
}

// Update modifies an existing item. Returns nil if not found.
func (s *ItemService) Update(id string, input UpdateItemInput) *Item {
	s.mu.Lock()
	defer s.mu.Unlock()

	item, exists := s.items[id]
	if !exists {
		return nil
	}

	if input.Name != nil {
		item.Name = *input.Name
	}
	if input.Description != nil {
		item.Description = *input.Description
	}
	if input.Status != nil {
		item.Status = *input.Status
	}
	item.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	return item
}

// Delete removes an item. Returns true if deleted.
func (s *ItemService) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.items[id]; !exists {
		return false
	}
	delete(s.items, id)
	return true
}
