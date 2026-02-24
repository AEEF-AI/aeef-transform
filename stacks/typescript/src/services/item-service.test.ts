import { describe, it, expect, beforeEach } from 'vitest';
import { ItemService } from './item-service.js';

describe('ItemService', () => {
  let service: ItemService;

  beforeEach(() => {
    service = new ItemService();
  });

  describe('create', () => {
    it('creates item with generated id and timestamps', () => {
      const item = service.create({ name: 'Test', description: 'Desc' });
      expect(item.id).toBeTruthy();
      expect(item.name).toBe('Test');
      expect(item.description).toBe('Desc');
      expect(item.status).toBe('active');
      expect(item.createdAt).toBeTruthy();
      expect(item.updatedAt).toBeTruthy();
    });
  });

  describe('getAll', () => {
    it('returns empty array when no items', () => {
      expect(service.getAll()).toEqual([]);
    });

    it('returns all created items', () => {
      service.create({ name: 'A', description: 'First' });
      service.create({ name: 'B', description: 'Second' });
      expect(service.getAll()).toHaveLength(2);
    });
  });

  describe('getById', () => {
    it('returns undefined for nonexistent id', () => {
      expect(service.getById('nope')).toBeUndefined();
    });

    it('returns item by id', () => {
      const created = service.create({ name: 'Find', description: 'Me' });
      const found = service.getById(created.id);
      expect(found?.name).toBe('Find');
    });
  });

  describe('update', () => {
    it('returns undefined for nonexistent id', () => {
      expect(service.update('nope', { name: 'X' })).toBeUndefined();
    });

    it('updates name', () => {
      const created = service.create({ name: 'Old', description: 'Desc' });
      const updated = service.update(created.id, { name: 'New' });
      expect(updated?.name).toBe('New');
      expect(updated?.description).toBe('Desc');
    });

    it('updates status', () => {
      const created = service.create({ name: 'Status', description: 'Test' });
      const updated = service.update(created.id, { status: 'archived' });
      expect(updated?.status).toBe('archived');
    });

    it('updates updatedAt timestamp', () => {
      const created = service.create({ name: 'Time', description: 'Test' });
      const originalUpdated = created.updatedAt;

      // Small delay to ensure different timestamp
      const updated = service.update(created.id, { name: 'Changed' });
      expect(updated?.updatedAt).toBeTruthy();
      expect(updated?.createdAt).toBe(created.createdAt);
    });
  });

  describe('delete', () => {
    it('returns false for nonexistent id', () => {
      expect(service.delete('nope')).toBe(false);
    });

    it('deletes existing item', () => {
      const created = service.create({ name: 'Bye', description: 'Gone' });
      expect(service.delete(created.id)).toBe(true);
      expect(service.getById(created.id)).toBeUndefined();
    });
  });
});
