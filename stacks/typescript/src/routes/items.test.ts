import { describe, it, expect, beforeEach } from 'vitest';
import request from 'supertest';
import { createApp } from '../app.js';

describe('Items Routes', () => {
  let app: ReturnType<typeof createApp>;

  beforeEach(() => {
    app = createApp();
  });

  describe('GET /api/items', () => {
    it('returns empty list initially', async () => {
      const res = await request(app).get('/api/items');
      expect(res.status).toBe(200);
      expect(res.body.data).toEqual([]);
      expect(res.body.count).toBe(0);
    });
  });

  describe('POST /api/items', () => {
    it('creates an item with valid input', async () => {
      const res = await request(app)
        .post('/api/items')
        .send({ name: 'Test Item', description: 'A test item' });
      expect(res.status).toBe(201);
      expect(res.body.data.name).toBe('Test Item');
      expect(res.body.data.status).toBe('active');
      expect(res.body.data).toHaveProperty('id');
    });

    it('rejects missing name', async () => {
      const res = await request(app)
        .post('/api/items')
        .send({ description: 'No name' });
      expect(res.status).toBe(400);
      expect(res.body.error).toBe('Validation failed');
    });

    it('rejects missing description', async () => {
      const res = await request(app)
        .post('/api/items')
        .send({ name: 'No description' });
      expect(res.status).toBe(400);
    });

    it('rejects non-object body', async () => {
      const res = await request(app)
        .post('/api/items')
        .send('not json')
        .set('Content-Type', 'application/json');
      expect(res.status).toBe(400);
    });
  });

  describe('GET /api/items/:id', () => {
    it('returns 404 for nonexistent item', async () => {
      const res = await request(app).get('/api/items/nonexistent');
      expect(res.status).toBe(404);
    });

    it('returns created item by id', async () => {
      const createRes = await request(app)
        .post('/api/items')
        .send({ name: 'Find Me', description: 'Findable' });
      const id = createRes.body.data.id as string;

      const res = await request(app).get(`/api/items/${id}`);
      expect(res.status).toBe(200);
      expect(res.body.data.name).toBe('Find Me');
    });
  });

  describe('PUT /api/items/:id', () => {
    it('updates an existing item', async () => {
      const createRes = await request(app)
        .post('/api/items')
        .send({ name: 'Original', description: 'Original desc' });
      const id = createRes.body.data.id as string;

      const res = await request(app)
        .put(`/api/items/${id}`)
        .send({ name: 'Updated' });
      expect(res.status).toBe(200);
      expect(res.body.data.name).toBe('Updated');
    });

    it('returns 404 for nonexistent item', async () => {
      const res = await request(app)
        .put('/api/items/nonexistent')
        .send({ name: 'Nope' });
      expect(res.status).toBe(404);
    });

    it('validates status values', async () => {
      const createRes = await request(app)
        .post('/api/items')
        .send({ name: 'Status Test', description: 'Testing' });
      const id = createRes.body.data.id as string;

      const res = await request(app)
        .put(`/api/items/${id}`)
        .send({ status: 'invalid' });
      expect(res.status).toBe(400);
    });
  });

  describe('DELETE /api/items/:id', () => {
    it('deletes an existing item', async () => {
      const createRes = await request(app)
        .post('/api/items')
        .send({ name: 'Delete Me', description: 'Gone soon' });
      const id = createRes.body.data.id as string;

      const res = await request(app).delete(`/api/items/${id}`);
      expect(res.status).toBe(204);

      const getRes = await request(app).get(`/api/items/${id}`);
      expect(getRes.status).toBe(404);
    });

    it('returns 404 for nonexistent item', async () => {
      const res = await request(app).delete('/api/items/nonexistent');
      expect(res.status).toBe(404);
    });
  });
});
