import { User } from '../users/user.entity';
import { AuthService } from './auth.service';

const BEARER_SCHEME = 'bearer';

/**
 * Extracts the bearer token from the `Authorization` header. The scheme is
 * matched case-insensitively and the first non-blank token wins, which is what
 * clients have always experienced.
 */
export function extractBearerToken(header: string | undefined): string | null {
  if (typeof header !== 'string') {
    return null;
  }
  const matches = header.match(/(\S+)\s+(\S+)/);
  if (!matches || matches[1].toLowerCase() !== BEARER_SCHEME) {
    return null;
  }
  return matches[2];
}

/**
 * JWT authentication guard: resolves the user a request is made for, or fails
 * with the 401 every request without a valid token has always received.
 */
export class JwtAuthGuard {
  constructor(private readonly authService: AuthService) {}

  canActivate(token: string | null): Promise<User> {
    return this.authService.verify(token ?? '');
  }
}
