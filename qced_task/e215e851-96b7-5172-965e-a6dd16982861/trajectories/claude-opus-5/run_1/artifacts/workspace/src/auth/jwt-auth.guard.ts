import type { RequestHandler } from 'express';
import passport from 'passport';

import { HttpException, UnauthorizedException } from '../http/exceptions';
import { User } from '../users/user.entity';
import { AuthenticatedRequest } from './authenticated-request';
import { JwtStrategy } from './jwt.strategy';

export const JWT_STRATEGY_NAME = 'jwt';

/**
 * JWT Authentication Guard
 *
 * Attaches the authenticated user to the request, or rejects the request as
 * unauthorized. Authentication failures are deliberately opaque: the client is
 * told nothing beyond the status.
 */
export function jwtAuthGuard(strategy: JwtStrategy): RequestHandler {
  passport.use(JWT_STRATEGY_NAME, strategy);

  return (req, res, next) => {
    const authenticate = passport.authenticate(
      JWT_STRATEGY_NAME,
      { session: false },
      (error: unknown, user: User | false | null) => {
        if (error || !user) {
          next(
            error instanceof HttpException
              ? error
              : (error ?? new UnauthorizedException()),
          );
          return;
        }
        (req as AuthenticatedRequest).user = user;
        next();
      },
    );
    authenticate(req, res, next);
  };
}
