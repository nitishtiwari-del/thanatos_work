import type { Request } from 'express';

import { User } from '../users/user.entity';

/** A request the JWT guard has already authenticated. */
export type AuthenticatedRequest = Request & { user: User };

/**
 * Reads the principal the JWT guard attached to the request.
 *
 * Guards always run ahead of the handlers they protect, so the principal is
 * present wherever this helper is used.
 */
export function authenticatedUser(req: Request): User {
  return (req as AuthenticatedRequest).user;
}
