import express from 'express';
import helmet from 'helmet';
import cors from 'cors';
import compression from 'compression';
import { pinoHttp } from 'pino-http';
import { logger } from './utils/logger.js';
import { rateLimiter } from './middleware/rate-limiter.js';
import { errorHandler } from './middleware/error-handler.js';
import { requestId } from './middleware/request-id.js';
import { healthRouter } from './routes/health.js';
import { itemsRouter } from './routes/items.js';

export function createApp(): express.Express {
  const app = express();

  // Security middleware
  app.use(helmet());
  app.use(cors());
  app.use(compression());

  // Request processing
  app.use(express.json({ limit: '1mb' }));
  app.use(requestId);
  app.use(pinoHttp({ logger }));
  app.use(rateLimiter);

  // Routes
  app.use('/health', healthRouter);
  app.use('/api/items', itemsRouter);

  // Error handling
  app.use(errorHandler);

  return app;
}
