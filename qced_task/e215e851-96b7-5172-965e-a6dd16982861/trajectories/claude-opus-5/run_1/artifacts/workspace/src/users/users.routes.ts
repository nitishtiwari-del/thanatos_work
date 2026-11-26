import { Router, type RequestHandler } from 'express';

import { authenticatedUser } from '../auth/authenticated-request';
import { json, RoutePipeline, withPipeline } from '../http/route';
import { CaslFactory } from '../casl/casl.factory';
import { policiesGuard } from '../casl/policies.guard';
import { DeleteUserPolicyHandler } from '../casl/policy-handlers';
import { UsersController } from './users.controller';

/**
 * Routes addressing a single user by name.
 *
 * Expressed as a pattern rather than a named parameter because the segment is
 * allowed to be empty: `/api/v1/users/` resolves to a lookup for the empty
 * username instead of to an unknown URL.
 */
const USERNAME_ROUTE = /^\/api\/v1\/users\/([^/]*)$/;

/** Reads the username captured by {@link USERNAME_ROUTE}. */
function username(params: Record<string, string>): string {
  return params[0];
}

/** User routes; every one of them requires a valid bearer token. */
export function createUsersRouter(
  pipeline: RoutePipeline,
  controller: UsersController,
  authGuard: RequestHandler,
  caslFactory: CaslFactory,
): Router {
  const router = Router({ caseSensitive: true, strict: true });

  router.get(
    '/api/v1/users/user',
    withPipeline(
      pipeline,
      authGuard,
      json(200, (req) => controller.getUser(authenticatedUser(req))),
    ),
  );

  router.get(
    USERNAME_ROUTE,
    withPipeline(
      pipeline,
      authGuard,
      json(200, (req) => controller.getUserByUsername(username(req.params))),
    ),
  );

  router.patch(
    '/api/v1/users',
    withPipeline(
      pipeline,
      authGuard,
      json(200, (req) => controller.patchUser(req.body)),
    ),
  );

  router.delete(
    USERNAME_ROUTE,
    withPipeline(
      pipeline,
      authGuard,
      policiesGuard(caslFactory, new DeleteUserPolicyHandler()),
      json(200, (req) => controller.deleteUserByUsername(username(req.params))),
    ),
  );

  return router;
}
