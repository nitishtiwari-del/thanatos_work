import { Router } from 'express';

import { AppController } from './app.controller';
import { json, RoutePipeline, withPipeline } from './http/route';

/** Root route of the API. */
export function createAppRouter(
  pipeline: RoutePipeline,
  controller: AppController,
): Router {
  const router = Router({ caseSensitive: true, strict: true });

  router.get(
    '/api',
    withPipeline(
      pipeline,
      json(200, () => controller.getStartingMessage()),
    ),
  );

  return router;
}
