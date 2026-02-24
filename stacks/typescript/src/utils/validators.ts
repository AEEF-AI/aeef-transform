export interface ValidationResult {
  valid: boolean;
  errors: string[];
}

export function validateCreateItem(body: unknown): ValidationResult {
  const errors: string[] = [];

  if (typeof body !== 'object' || body === null) {
    return { valid: false, errors: ['Request body must be a JSON object'] };
  }

  const obj = body as Record<string, unknown>;

  if (typeof obj.name !== 'string' || obj.name.trim().length === 0) {
    errors.push('name is required and must be a non-empty string');
  } else if (obj.name.length > 255) {
    errors.push('name must be 255 characters or fewer');
  }

  if (typeof obj.description !== 'string') {
    errors.push('description is required and must be a string');
  } else if (obj.description.length > 2000) {
    errors.push('description must be 2000 characters or fewer');
  }

  return { valid: errors.length === 0, errors };
}

export function validateUpdateItem(body: unknown): ValidationResult {
  const errors: string[] = [];

  if (typeof body !== 'object' || body === null) {
    return { valid: false, errors: ['Request body must be a JSON object'] };
  }

  const obj = body as Record<string, unknown>;

  if (obj.name !== undefined) {
    if (typeof obj.name !== 'string' || obj.name.trim().length === 0) {
      errors.push('name must be a non-empty string');
    } else if (obj.name.length > 255) {
      errors.push('name must be 255 characters or fewer');
    }
  }

  if (obj.description !== undefined) {
    if (typeof obj.description !== 'string') {
      errors.push('description must be a string');
    } else if (obj.description.length > 2000) {
      errors.push('description must be 2000 characters or fewer');
    }
  }

  if (obj.status !== undefined) {
    const validStatuses = ['active', 'inactive', 'archived'];
    if (!validStatuses.includes(obj.status as string)) {
      errors.push(`status must be one of: ${validStatuses.join(', ')}`);
    }
  }

  return { valid: errors.length === 0, errors };
}
