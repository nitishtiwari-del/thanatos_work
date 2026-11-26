import { DataIntegrityViolationError } from '../exception/dataIntegrityViolationError.js';

/** In-memory refresh token store; `tokenHash` is unique, as the column was. */
export class RefreshTokenRepository {
  #tokensById = new Map();
  #identity = 0;

  findByTokenHash(tokenHash) {
    for (const token of this.#tokensById.values()) {
      if (token.tokenHash === tokenHash) {
        return token;
      }
    }
    return null;
  }

  save(refreshToken) {
    if (refreshToken.id !== null && this.#tokensById.has(refreshToken.id)) {
      return refreshToken;
    }
    refreshToken.id = ++this.#identity;
    if (this.findByTokenHash(refreshToken.tokenHash) !== null) {
      throw new DataIntegrityViolationError('could not execute statement [Unique index or primary key violation: REFRESH_TOKEN(TOKEN_HASH)]');
    }
    this.#tokensById.set(refreshToken.id, refreshToken);
    return refreshToken;
  }

  deleteByUsername(username) {
    for (const [id, token] of this.#tokensById) {
      if (token.username === username) {
        this.#tokensById.delete(id);
      }
    }
  }

  /** `update RefreshToken t set t.revoked = true where t.username = :username and t.revoked = false` */
  revokeAllByUsername(username) {
    let updated = 0;
    for (const token of this.#tokensById.values()) {
      if (token.username === username && !token.revoked) {
        token.revoked = true;
        updated++;
      }
    }
    return updated;
  }
}
