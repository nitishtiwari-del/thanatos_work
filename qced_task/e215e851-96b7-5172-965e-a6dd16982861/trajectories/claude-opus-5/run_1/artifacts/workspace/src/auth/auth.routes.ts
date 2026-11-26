import { Router } from 'express';

import { json, RoutePipeline, withPipeline } from '../http/route';
import { AuthController } from './auth.controller';

/** Authentication routes; both are publicly reachable by design. */
export function createAuthRouter(
  pipeline: RoutePipeline,
  controller: AuthController,
): Router {
  const router = Router({ caseSensitive: true, strict: true });

  router.post(
    '/api/v1/auth/login',
    withPipeline(
      pipeline,
      json(201, (req) => controller.login(req.body)),
    ),
  );

  router.post(
    '/api/v1/auth/register',
    withPipeline(
      pipeline,
      json(201, (req) => controller.register(req.body)),
    ),
  );

  return router;
}
