import { createHash, randomBytes } from 'node:crypto';

import { CustomException } from '../exception/customException.js';
import { logger } from '../logging.js';
import { RefreshToken } from '../model/refreshToken.js';

const TOKEN_BYTES = 32;

/**
 * Issues, rotates and revokes refresh tokens.
 *
 * Refresh tokens are opaque random strings rather than JWTs: they are checked against the store
 * on every use, which is what makes them revocable. Only their hash is persisted.
 */
export class RefreshTokenService {
  #refreshTokenRepository;
  #refreshValidityInMilliseconds;

  constructor({ refreshTokenRepository, refreshValidityInMilliseconds }) {
    this.#refreshTokenRepository = refreshTokenRepository;
    this.#refreshValidityInMilliseconds = refreshValidityInMilliseconds;
  }

  /** Creates a new refresh token for the user and returns the raw value (never stored). */
  issue(username) {
    const rawToken = randomBytes(TOKEN_BYTES).toString('base64url');

    const refreshToken = new RefreshToken();
    refreshToken.tokenHash = hash(rawToken);
    refreshToken.username = username;
    refreshToken.expiryDate = Date.now() + this.#refreshValidityInMilliseconds;
    refreshToken.revoked = false;
    this.#refreshTokenRepository.save(refreshToken);

    return rawToken;
  }

  /**
   * Validates the presented refresh token and rotates it: the old token is revoked and a new one
   * issued. Returns the username the token belongs to, along with its replacement.
   *
   * Presenting an already-revoked token is treated as a possible token theft (the legitimate
   * client and an attacker both hold a copy), so every token for that user is revoked. The
   * revocation is kept even though the request is then rejected — otherwise the stolen tokens
   * would stay usable.
   */
  rotate(rawToken) {
    const refreshToken = this.#refreshTokenRepository.findByTokenHash(hash(rawToken));
    if (refreshToken === null) {
      throw new CustomException('Invalid refresh token', 401);
    }

    if (refreshToken.revoked) {
      logger.warn(
        `Refresh token reuse detected for user ${refreshToken.username}; revoking all tokens`,
      );
      this.#refreshTokenRepository.revokeAllByUsername(refreshToken.username);
      throw new CustomException('Invalid refresh token', 401);
    }
    if (refreshToken.expired) {
      throw new CustomException('Expired refresh token', 401);
    }

    refreshToken.revoked = true;
    this.#refreshTokenRepository.save(refreshToken);

    return { username: refreshToken.username, newRefreshToken: this.issue(refreshToken.username) };
  }

  /** Revokes the presented token. Unknown tokens are ignored so logout is always idempotent. */
  revoke(rawToken) {
    const refreshToken = this.#refreshTokenRepository.findByTokenHash(hash(rawToken));
    if (refreshToken !== null) {
      refreshToken.revoked = true;
      this.#refreshTokenRepository.save(refreshToken);
    }
  }

  /** Removes every token belonging to a user, e.g. when the account is deleted. */
  deleteAllForUser(username) {
    this.#refreshTokenRepository.deleteByUsername(username);
  }
}

function hash(rawToken) {
  return createHash('sha256').update(rawToken, 'utf8').digest('hex');
}
