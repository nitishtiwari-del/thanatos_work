import type { IncomingMessage } from 'http';

import { Reply } from './reply';

const ALLOWED_METHODS = 'GET,HEAD,POST';

/**
 * Cross-origin handling with the same defaults the service has always used:
 * any origin is allowed, preflights are answered before anything else runs
 * (so security and rate-limit headers never appear on them), and a preflight
 * without the required headers is rejected as text/plain.
 */
export function handleCors(req: IncomingMessage, reply: Reply): boolean {
  reply.header('access-control-allow-origin', '*');

  if (req.method !== 'OPTIONS') {
    return false;
  }

  if (!req.headers.origin || !req.headers['access-control-request-method']) {
    reply.status(400).type('text/plain').send('Invalid Preflight Request');
    return true;
  }

  reply
    .header('access-control-allow-methods', ALLOWED_METHODS)
    .header('vary', 'Access-Control-Request-Headers');

  const allowedHeaders = req.headers['access-control-request-headers'];
  if (allowedHeaders !== undefined) {
    reply.header('access-control-allow-headers', allowedHeaders);
  }

  reply.status(204).header('content-length', '0').send();
  return true;
}
