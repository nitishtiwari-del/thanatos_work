import type { RequestHandler } from 'express';
import helmet from 'helmet';

/**
 * Security headers applied to every request that reaches the application.
 *
 * `script-src-attr` is relaxed because the bundled Swagger UI page uses inline
 * event handler attributes; every other directive keeps helmet's defaults.
 */
export function securityHeadersMiddleware(): RequestHandler {
  return helmet({
    contentSecurityPolicy: {
      directives: {
        'script-src-attr': ["'unsafe-inline'"],
      },
    },
  });
}
