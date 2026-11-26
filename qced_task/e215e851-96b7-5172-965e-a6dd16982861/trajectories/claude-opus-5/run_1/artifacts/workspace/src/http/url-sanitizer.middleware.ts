import type { RequestHandler } from 'express';

/**
 * Percent-encoded characters that must survive path decoding because they are
 * reserved delimiters: decoding them before routing would change the shape of
 * the path. They are left encoded here and decoded later, per path parameter.
 */
const RESERVED_ESCAPES = new Set([
  '%25', // %
  '%23', // #
  '%24', // $
  '%26', // &
  '%2B', // +
  '%2C', // ,
  '%2F', // /
  '%3A', // :
  '%3B', // ;
  '%3D', // =
  '%3F', // ?
  '%40', // @
]);

interface SanitizedUrl {
  path: string;
  search: string;
}

/**
 * Splits a request URL into path and query string and decodes the path, unless
 * it only contains reserved escapes - in which case decoding is deferred to
 * the per-parameter decoding the router performs.
 *
 * @throws URIError when the path contains a malformed percent sequence.
 */
function sanitizeUrl(url: string): SanitizedUrl {
  let shouldDecode = false;
  let path = url;
  let search = '';

  for (let i = 1; i < path.length; i++) {
    const char = path[i];

    if (char === '%') {
      if (!RESERVED_ESCAPES.has(path.slice(i, i + 3).toUpperCase())) {
        shouldDecode = true;
      } else {
        i += 2;
      }
    } else if (char === '?' || char === '#') {
      search = path.slice(i);
      path = path.slice(0, i);
      break;
    }
  }

  return { path: shouldDecode ? decodeURI(path) : path, search };
}

/**
 * Rejects requests whose URL cannot be decoded and normalises the ones that
 * can, so routing always sees a decoded path.
 *
 * The rejection is written straight to the socket: a URL this broken never
 * reaches the application, so none of the application's response headers
 * apply to it.
 */
export function urlSanitizerMiddleware(): RequestHandler {
  return (req, res, next) => {
    let sanitized: SanitizedUrl;
    try {
      sanitized = sanitizeUrl(req.url);
    } catch {
      const body = JSON.stringify({
        error: 'Bad Request',
        code: 'FST_ERR_BAD_URL',
        message: `'${req.url}' is not a valid url component`,
        statusCode: 400,
      });
      res.writeHead(400, {
        'Content-Type': 'application/json',
        'Content-Length': Buffer.byteLength(body),
      });
      res.end(body);
      return;
    }

    req.url = sanitized.path + sanitized.search;
    next();
  };
}
