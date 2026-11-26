import type { RequestHandler } from 'express';
import type { ServerResponse } from 'http';

import { getPendingHeader, send, setPendingHeader } from './reply';

const ALLOWED_ORIGIN = '*';
const ALLOWED_METHODS = 'GET,HEAD,POST';
const PREFLIGHT_SUCCESS_STATUS = 204;
const VARY_PREFLIGHT_FIELD = 'Access-Control-Request-Headers';

/**
 * Appends a field name to the `Vary` header without duplicating it.
 */
function addToVary(res: ServerResponse, fieldName: string): void {
  const current = getPendingHeader(res, 'vary');
  if (!current) {
    setPendingHeader(res, 'vary', fieldName);
    return;
  }
  if (current === '*') {
    return;
  }
  const fields = current
    .toLowerCase()
    .split(',')
    .map((field) => field.trim())
    .filter(Boolean);
  if (fields.includes('*')) {
    setPendingHeader(res, 'vary', '*');
    return;
  }
  if (!fields.includes(fieldName.toLowerCase())) {
    setPendingHeader(res, 'vary', `${current}, ${fieldName}`);
  }
}

/**
 * CORS support for the API.
 *
 * Every response advertises the wildcard origin. Preflights are answered here,
 * before authentication or routing, so that browsers - which strip most
 * headers from a preflight - are never rejected by a guard. A strict preflight
 * is required: an `OPTIONS` request without both `Origin` and
 * `Access-Control-Request-Method` is rejected as malformed rather than being
 * routed.
 */
export function corsMiddleware(): RequestHandler {
  return (req, res, next) => {
    setPendingHeader(res, 'access-control-allow-origin', ALLOWED_ORIGIN);

    if (req.method !== 'OPTIONS') {
      next();
      return;
    }

    if (!req.headers.origin || !req.headers['access-control-request-method']) {
      send(res, 400, Buffer.from('Invalid Preflight Request'), 'text/plain');
      return;
    }

    setPendingHeader(res, 'access-control-allow-methods', ALLOWED_METHODS);
    addToVary(res, VARY_PREFLIGHT_FIELD);

    const requestedHeaders = req.headers['access-control-request-headers'];
    if (requestedHeaders !== undefined) {
      setPendingHeader(
        res,
        'access-control-allow-headers',
        Array.isArray(requestedHeaders)
          ? requestedHeaders.join(',')
          : requestedHeaders,
      );
    }

    // Safari (and potentially other browsers) need an explicit zero length for
    // a 204 or they hang waiting for a body.
    setPendingHeader(res, 'content-length', '0');
    send(res, PREFLIGHT_SUCCESS_STATUS);
  };
}
