import { v4 as uuidv4 } from 'uuid';

export interface Item {
  id: string;
  name: string;
  description: string;
  status: 'active' | 'inactive' | 'archived';
  createdAt: string;
  updatedAt: string;
}

export interface CreateItemInput {
  name: string;
  description: string;
}

export interface UpdateItemInput {
  name?: string;
  description?: string;
  status?: 'active' | 'inactive' | 'archived';
}

export class ItemService {
  private items: Map<string, Item> = new Map();

  getAll(): Item[] {
    return Array.from(this.items.values());
  }

  getById(id: string): Item | undefined {
    return this.items.get(id);
  }

  create(input: CreateItemInput): Item {
    const now = new Date().toISOString();
    const item: Item = {
      id: uuidv4(),
      name: input.name,
      description: input.description,
      status: 'active',
      createdAt: now,
      updatedAt: now,
    };
    this.items.set(item.id, item);
    return item;
  }

  update(id: string, input: UpdateItemInput): Item | undefined {
    const existing = this.items.get(id);
    if (!existing) return undefined;

    const updated: Item = {
      ...existing,
      ...input,
      updatedAt: new Date().toISOString(),
    };
    this.items.set(id, updated);
    return updated;
  }

  delete(id: string): boolean {
    return this.items.delete(id);
  }
}
