import { Router } from 'express';
import type { Request, Response } from 'express';
import { ItemService } from '../services/item-service.js';
import { validateCreateItem, validateUpdateItem } from '../utils/validators.js';

export const itemsRouter = Router();
const service = new ItemService();

itemsRouter.get('/', (_req: Request, res: Response) => {
  const items = service.getAll();
  res.json({ data: items, count: items.length });
});

itemsRouter.get('/:id', (req: Request, res: Response) => {
  const item = service.getById(req.params.id);
  if (!item) {
    res.status(404).json({ error: 'Item not found' });
    return;
  }
  res.json({ data: item });
});

itemsRouter.post('/', (req: Request, res: Response) => {
  const validation = validateCreateItem(req.body);
  if (!validation.valid) {
    res.status(400).json({ error: 'Validation failed', details: validation.errors });
    return;
  }
  const item = service.create(req.body);
  res.status(201).json({ data: item });
});

itemsRouter.put('/:id', (req: Request, res: Response) => {
  const validation = validateUpdateItem(req.body);
  if (!validation.valid) {
    res.status(400).json({ error: 'Validation failed', details: validation.errors });
    return;
  }
  const item = service.update(req.params.id, req.body);
  if (!item) {
    res.status(404).json({ error: 'Item not found' });
    return;
  }
  res.json({ data: item });
});

itemsRouter.delete('/:id', (req: Request, res: Response) => {
  const deleted = service.delete(req.params.id);
  if (!deleted) {
    res.status(404).json({ error: 'Item not found' });
    return;
  }
  res.status(204).send();
});
