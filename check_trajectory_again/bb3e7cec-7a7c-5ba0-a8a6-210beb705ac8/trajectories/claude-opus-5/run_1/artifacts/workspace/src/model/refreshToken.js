/**
 * A refresh token issued to a user. Only the SHA-256 hash of the token is stored, so a store
 * leak does not hand out usable tokens. Tokens are single-use: refreshing revokes the presented
 * token and issues a new one.
 */
export class RefreshToken {
  id = null;
  tokenHash = null;
  username = null;
  expiryDate = null;
  revoked = false;

  get expired() {
    return this.expiryDate < Date.now();
  }
}
