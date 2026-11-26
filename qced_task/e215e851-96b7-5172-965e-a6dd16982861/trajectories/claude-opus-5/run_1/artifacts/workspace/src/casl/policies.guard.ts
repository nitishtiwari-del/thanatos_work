import type { RequestHandler } from 'express';

import { authenticatedUser } from '../auth/authenticated-request';
import { ForbiddenException } from '../http/exceptions';
import { AppAbility, CaslFactory } from './casl.factory';
import { PolicyHandler } from './policy-handlers';

function execPolicyHandler(
  handler: PolicyHandler,
  ability: AppAbility,
): boolean {
  if (typeof handler === 'function') {
    return handler(ability);
  }
  return handler.handle(ability);
}

/**
 * Authorisation guard: derives the caller's abilities from its roles and
 * requires every supplied policy to hold before the route runs.
 */
export function policiesGuard(
  caslFactory: CaslFactory,
  ...policyHandlers: PolicyHandler[]
): RequestHandler {
  return (req, _res, next) => {
    const ability = caslFactory.createForUser(authenticatedUser(req));
    const allowed = policyHandlers.every((handler) =>
      execPolicyHandler(handler, ability),
    );
    next(allowed ? undefined : new ForbiddenException());
  };
}
