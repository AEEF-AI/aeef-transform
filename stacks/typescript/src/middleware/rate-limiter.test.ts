import { describe, it, expect } from 'vitest';
import request from 'supertest';
import express from 'express';
import { rateLimiter } from './rate-limiter.js';

describe('Rate Limiter', () => {
  it('allows requests under the limit', async () => {
    const app = express();
    app.use(rateLimiter);
    app.get('/test', (_req, res) => res.json({ ok: true }));

    const res = await request(app).get('/test');
    expect(res.status).toBe(200);
  });

  it('includes rate limit headers', async () => {
    const app = express();
    app.use(rateLimiter);
    app.get('/test', (_req, res) => res.json({ ok: true }));

    const res = await request(app).get('/test');
    expect(res.headers).toHaveProperty('ratelimit-limit');
  });
});
