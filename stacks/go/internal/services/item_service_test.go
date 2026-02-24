package services

import "testing"

func TestCreateItem(t *testing.T) {
	svc := NewItemService()
	item := svc.Create(CreateItemInput{Name: "Test", Description: "Desc"})

	if item.ID == "" {
		t.Fatal("expected non-empty ID")
	}
	if item.Name != "Test" {
		t.Fatalf("expected Test, got %s", item.Name)
	}
	if item.Status != "active" {
		t.Fatalf("expected active, got %s", item.Status)
	}
}

func TestGetAllEmpty(t *testing.T) {
	svc := NewItemService()
	items := svc.GetAll()
	if len(items) != 0 {
		t.Fatalf("expected 0, got %d", len(items))
	}
}

func TestGetAllReturnsItems(t *testing.T) {
	svc := NewItemService()
	svc.Create(CreateItemInput{Name: "A", Description: "First"})
	svc.Create(CreateItemInput{Name: "B", Description: "Second"})
	if len(svc.GetAll()) != 2 {
		t.Fatalf("expected 2 items")
	}
}

func TestGetByIDNotFound(t *testing.T) {
	svc := NewItemService()
	if svc.GetByID("nope") != nil {
		t.Fatal("expected nil")
	}
}

func TestGetByIDReturns(t *testing.T) {
	svc := NewItemService()
	created := svc.Create(CreateItemInput{Name: "Find", Description: "Me"})
	found := svc.GetByID(created.ID)
	if found == nil || found.Name != "Find" {
		t.Fatal("expected to find item")
	}
}

func TestUpdateNotFound(t *testing.T) {
	svc := NewItemService()
	name := "X"
	if svc.Update("nope", UpdateItemInput{Name: &name}) != nil {
		t.Fatal("expected nil")
	}
}

func TestUpdateName(t *testing.T) {
	svc := NewItemService()
	created := svc.Create(CreateItemInput{Name: "Old", Description: "Desc"})
	newName := "New"
	updated := svc.Update(created.ID, UpdateItemInput{Name: &newName})
	if updated == nil || updated.Name != "New" {
		t.Fatal("expected updated name")
	}
	if updated.Description != "Desc" {
		t.Fatal("expected description unchanged")
	}
}

func TestUpdateStatus(t *testing.T) {
	svc := NewItemService()
	created := svc.Create(CreateItemInput{Name: "Status", Description: "Test"})
	status := "archived"
	updated := svc.Update(created.ID, UpdateItemInput{Status: &status})
	if updated == nil || updated.Status != "archived" {
		t.Fatal("expected archived status")
	}
}

func TestDeleteNotFound(t *testing.T) {
	svc := NewItemService()
	if svc.Delete("nope") {
		t.Fatal("expected false")
	}
}

func TestDeleteExisting(t *testing.T) {
	svc := NewItemService()
	created := svc.Create(CreateItemInput{Name: "Bye", Description: "Gone"})
	if !svc.Delete(created.ID) {
		t.Fatal("expected true")
	}
	if svc.GetByID(created.ID) != nil {
		t.Fatal("expected nil after delete")
	}
}
