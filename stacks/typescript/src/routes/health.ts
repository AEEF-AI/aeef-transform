import { Router } from 'express';

export const healthRouter = Router();

healthRouter.get('/', (_req, res) => {
  res.json({
    status: 'healthy',
    timestamp: new Date().toISOString(),
    version: process.env.npm_package_version ?? '1.0.0',
    uptime: process.uptime(),
  });
});

healthRouter.get('/ready', (_req, res) => {
  // Add dependency checks here (database, cache, etc.)
  res.json({ status: 'ready' });
});

healthRouter.get('/live', (_req, res) => {
  res.json({ status: 'alive' });
});
