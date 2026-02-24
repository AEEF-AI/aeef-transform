import { describe, it, expect } from 'vitest';
import { validateCreateItem, validateUpdateItem } from './validators.js';

describe('validateCreateItem', () => {
  it('accepts valid input', () => {
    const result = validateCreateItem({ name: 'Test', description: 'Desc' });
    expect(result.valid).toBe(true);
    expect(result.errors).toEqual([]);
  });

  it('rejects non-object body', () => {
    expect(validateCreateItem(null).valid).toBe(false);
    expect(validateCreateItem('string').valid).toBe(false);
    expect(validateCreateItem(42).valid).toBe(false);
  });

  it('rejects empty name', () => {
    const result = validateCreateItem({ name: '', description: 'Desc' });
    expect(result.valid).toBe(false);
    expect(result.errors).toContain('name is required and must be a non-empty string');
  });

  it('rejects long name', () => {
    const result = validateCreateItem({ name: 'x'.repeat(256), description: 'Desc' });
    expect(result.valid).toBe(false);
  });

  it('rejects missing description', () => {
    const result = validateCreateItem({ name: 'Test' });
    expect(result.valid).toBe(false);
  });

  it('rejects long description', () => {
    const result = validateCreateItem({ name: 'Test', description: 'x'.repeat(2001) });
    expect(result.valid).toBe(false);
  });
});

describe('validateUpdateItem', () => {
  it('accepts valid partial update', () => {
    expect(validateUpdateItem({ name: 'New' }).valid).toBe(true);
    expect(validateUpdateItem({ status: 'archived' }).valid).toBe(true);
  });

  it('accepts empty update', () => {
    expect(validateUpdateItem({}).valid).toBe(true);
  });

  it('rejects non-object body', () => {
    expect(validateUpdateItem(null).valid).toBe(false);
  });

  it('rejects invalid status', () => {
    const result = validateUpdateItem({ status: 'deleted' });
    expect(result.valid).toBe(false);
  });

  it('accepts valid statuses', () => {
    expect(validateUpdateItem({ status: 'active' }).valid).toBe(true);
    expect(validateUpdateItem({ status: 'inactive' }).valid).toBe(true);
    expect(validateUpdateItem({ status: 'archived' }).valid).toBe(true);
  });
});
