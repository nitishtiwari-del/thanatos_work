import { CustomException } from '../exception/customException.js';
import { logger } from '../logging.js';

/**
 * Authenticates a request from its access token.
 *
 * Endpoints that authenticate by other means must stay reachable with an expired access token —
 * refreshing is exactly what a client does once its access token is no longer valid, and clients
 * routinely keep sending the stale `Authorization` header while doing so. Those endpoints are
 * skipped rather than merely permitted, and the comparison is against the *raw* request URI, so
 * a request to `/users/refresh;x=y` — which still reaches the refresh handler — is filtered.
 */
const UNAUTHENTICATED_PATHS = new Set([
  '/users/signin',
  '/users/signup',
  '/users/refresh',
  '/users/logout',
]);

export class JwtTokenFilter {
  #jwtTokenProvider;

  constructor(jwtTokenProvider) {
    this.#jwtTokenProvider = jwtTokenProvider;
  }

  shouldNotFilter(rawPath) {
    return UNAUTHENTICATED_PATHS.has(rawPath);
  }

  /**
   * Returns the authentication for the request, or `null` when it carries no access token.
   *
   * @throws {CustomException} 401, for a token that cannot be accepted
   */
  authenticate(request) {
    const token = this.#jwtTokenProvider.resolveToken(request);
    try {
      if (token !== null && this.#jwtTokenProvider.validateToken(token)) {
        return this.#jwtTokenProvider.getAuthentication(token);
      }
    } catch (error) {
      if (error instanceof CustomException) {
        logger.debug(`JWT authentication failed: ${error.message}`);
      }
      throw error;
    }
    return null;
  }
}
