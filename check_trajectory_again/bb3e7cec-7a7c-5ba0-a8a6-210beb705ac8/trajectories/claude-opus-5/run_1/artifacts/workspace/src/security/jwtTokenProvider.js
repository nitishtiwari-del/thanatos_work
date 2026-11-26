import { createHash, createHmac, timingSafeEqual } from 'node:crypto';
import { gunzipSync, inflateSync } from 'node:zlib';

import { CustomException } from '../exception/customException.js';
import { logger } from '../logging.js';

/**
 * Access token creation and verification.
 *
 * The token format and the acceptance rules are those of the JJWT 0.12 parser the original
 * used: a compact JWS, `HS256` over a key derived from the configured secret with SHA-256,
 * `sub`, `auth`, `iat` and `exp` claims, numeric dates in seconds.
 */

/** A `JwtException` (or the `IllegalArgumentException` the parser throws): rejected as a 401. */
export class JwtError extends Error {
  constructor(message) {
    super(message);
    this.name = 'JwtException';
  }
}

/**
 * A claim that is not of the type the caller asked for. `Claims#getSubject` throws this outside
 * the `try` block that turns parse failures into a 401, so it escapes the filter as a 500.
 */
export class JwtRequiredTypeError extends Error {
  constructor(message) {
    super(message);
    this.name = 'RequiredTypeException';
  }
}

const BASE64URL = /^[A-Za-z0-9_-]*={0,2}$/;

function encodeSegment(value) {
  return Buffer.from(JSON.stringify(value), 'utf8').toString('base64url');
}

function decodeSegment(segment, what) {
  if (!BASE64URL.test(segment)) {
    throw new JwtError(`Illegal base64url character in the JWT ${what}`);
  }
  return Buffer.from(segment, 'base64url');
}

function parseJson(bytes, what) {
  let value;
  try {
    value = JSON.parse(bytes.toString('utf8'));
  } catch (error) {
    throw new JwtError(`Unable to read JWT ${what}: ${error.message}`);
  }
  if (value === null || typeof value !== 'object' || Array.isArray(value)) {
    throw new JwtError(`JWT ${what} is not a JSON object`);
  }
  return value;
}

/** JJWT's `JwtDateConverter`: numbers and numeric strings are seconds, ISO-8601 is accepted. */
function toDate(value, name) {
  if (value === undefined || value === null) {
    return null;
  }
  if (typeof value === 'number') {
    return Math.trunc(value) * 1000;
  }
  if (typeof value === 'string') {
    if (/^[+-]?[0-9]+$/.test(value.trim())) {
      return Number.parseInt(value.trim(), 10) * 1000;
    }
    const parsed = Date.parse(value);
    if (!Number.isNaN(parsed)) {
      return parsed;
    }
    throw new JwtError(`Cannot parse '${name}' value '${value}' as a date`);
  }
  throw new JwtError(`Cannot create a date from the '${name}' value`);
}

function decompress(bytes, zip) {
  try {
    if (zip === 'DEF') {
      return inflateSync(bytes);
    }
    if (zip === 'GZIP') {
      return gunzipSync(bytes);
    }
  } catch (error) {
    throw new JwtError(`Unable to decompress the JWT payload: ${error.message}`);
  }
  throw new JwtError(`Unsupported compression algorithm '${zip}'`);
}

export class JwtTokenProvider {
  #signingKey;
  #validityInMilliseconds;
  #myUserDetails;

  constructor({ secretKey, validityInMilliseconds, myUserDetails }) {
    // `Keys.hmacShaKeyFor(sha256(secret))`: the secret is hashed so that any secret length
    // yields a key strong enough for HS256.
    this.#signingKey = createHash('sha256').update(secretKey, 'utf8').digest();
    this.#validityInMilliseconds = validityInMilliseconds;
    this.#myUserDetails = myUserDetails;
  }

  createToken(username, appUserRoles) {
    const roleNames = appUserRoles.map((role) => {
      if (role === null || role === undefined) {
        // `AppUserRole::name` on a null element; nothing handles it, so it is a 500.
        throw new TypeError('Cannot invoke "AppUserRole.name()" because the element is null');
      }
      return role;
    });
    const now = Date.now();
    const header = { alg: 'HS256' };
    // A claim whose value is an empty collection is dropped by the builder's claim map.
    const payload = {
      sub: username,
      ...(roleNames.length > 0 ? { auth: roleNames } : {}),
      iat: Math.trunc(now / 1000),
      exp: Math.trunc((now + this.#validityInMilliseconds) / 1000),
    };
    const signingInput = `${encodeSegment(header)}.${encodeSegment(payload)}`;
    return `${signingInput}.${this.#sign(signingInput)}`;
  }

  /** Access token lifetime in seconds, as reported to clients in the auth response. */
  get validityInSeconds() {
    return Math.trunc(this.#validityInMilliseconds / 1000);
  }

  getAuthentication(token) {
    const userDetails = this.#myUserDetails.loadUserByUsername(this.getUsername(token));
    return { principal: userDetails, authorities: userDetails.authorities };
  }

  getUsername(token) {
    const { sub } = this.#parse(token);
    if (sub === undefined || sub === null) {
      return null;
    }
    if (typeof sub !== 'string') {
      throw new JwtRequiredTypeError(
        'Expected value to be of type: class java.lang.String, but was a different type',
      );
    }
    return sub;
  }

  resolveToken(request) {
    const bearerToken = request.headers.authorization;
    if (bearerToken !== undefined && bearerToken.startsWith('Bearer ')) {
      return bearerToken.slice(7);
    }
    return null;
  }

  validateToken(token) {
    try {
      this.#parse(token);
      return true;
    } catch (error) {
      if (error instanceof JwtError) {
        logger.debug('Invalid JWT token', error.message);
        throw new CustomException('Expired or invalid JWT token', 401);
      }
      throw error;
    }
  }

  #sign(signingInput) {
    return createHmac('sha256', this.#signingKey).update(signingInput, 'utf8').digest('base64url');
  }

  /** `Jwts.parser().verifyWith(key).build().parseSignedClaims(token)`. */
  #parse(token) {
    if (typeof token !== 'string' || token.trim().length === 0) {
      throw new JwtError('JWT string cannot be null or empty');
    }
    const parts = token.split('.');
    if (parts.length === 2) {
      throw new JwtError('Unsecured JWTs are not supported; a signature is required');
    }
    if (parts.length !== 3) {
      throw new JwtError('Malformed JWT: expected exactly 2 period characters');
    }
    const [encodedHeader, encodedPayload, encodedSignature] = parts;

    const header = parseJson(decodeSegment(encodedHeader, 'header'), 'header');
    const alg = header.alg;
    if (alg === undefined || alg === null) {
      throw new JwtError('Malformed JWT: missing required "alg" header parameter');
    }
    if (alg === 'none') {
      throw new JwtError(
        'The JWS header references signature algorithm "none" yet the compact JWS string contains a signature',
      );
    }
    if (alg !== 'HS256') {
      // Any other algorithm cannot be used with this key: an HMAC algorithm stronger than
      // HS256 rejects the 256-bit key as too weak, an asymmetric one rejects it as the wrong
      // kind of key, and an unknown one is unsupported.
      throw new JwtError(`The signing key is not suitable for the "${alg}" algorithm`);
    }

    const signature = decodeSegment(encodedSignature, 'signature');
    const expected = createHmac('sha256', this.#signingKey)
      .update(`${encodedHeader}.${encodedPayload}`, 'utf8')
      .digest();
    if (signature.length !== expected.length || !timingSafeEqual(signature, expected)) {
      throw new JwtError('JWT signature does not match the locally computed signature');
    }

    let payloadBytes = decodeSegment(encodedPayload, 'payload');
    if (header.zip !== undefined && header.zip !== null) {
      payloadBytes = decompress(payloadBytes, header.zip);
    }
    const claims = parseJson(payloadBytes, 'payload');

    const now = Date.now();
    const expiration = toDate(claims.exp, 'exp');
    if (expiration !== null && now > expiration) {
      throw new JwtError('JWT expired');
    }
    const notBefore = toDate(claims.nbf, 'nbf');
    if (notBefore !== null && now < notBefore) {
      throw new JwtError('JWT must not be accepted before the "nbf" claim');
    }
    toDate(claims.iat, 'iat');

    return claims;
  }
}
