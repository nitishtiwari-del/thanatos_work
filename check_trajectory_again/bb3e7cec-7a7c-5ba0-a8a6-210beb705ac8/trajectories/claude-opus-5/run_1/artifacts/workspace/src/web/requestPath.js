/**
 * Request target parsing, reproducing what the servlet container and Spring MVC do with a URI
 * before any application code sees it.
 *
 * Two different views of the path are needed, exactly as in the original stack:
 *
 *  - the *raw* request URI (`HttpServletRequest#getRequestURI`), which keeps percent-encoding,
 *    dot segments and path parameters. `JwtTokenFilter#shouldNotFilter` compares against it.
 *  - the *parsed* path (Spring's `RequestPath`), whose segments have their path parameters
 *    stripped and are percent-decoded. Handler mappings and Spring Security's request matchers
 *    both match against this one.
 *
 * The container rejects some request targets outright, before the filter chain runs, which is
 * why those rejections carry none of the application's response headers.
 */

/** A request target the container refuses to process (bare 400, no filter chain involved). */
export class BadRequestTargetError extends Error {}

// The characters the container accepts in a request target: ASCII, no controls, and none of
// the characters RFC 3986 and RFC 7230 exclude (`"`, `#`, `<`, `>`, `\`, `^`, backtick, `{`,
// `|`, `}` and space). The relaxed-character options are empty by default.
const ALLOWED_TARGET_CHARS = new Set(
  "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~:/?[]@!$&'()*+,;=%",
);

function decodeOctets(text) {
  const bytes = [];
  for (let i = 0; i < text.length; i++) {
    const char = text[i];
    if (char === '%') {
      const hex = text.slice(i + 1, i + 3);
      if (!/^[0-9a-fA-F]{2}$/.test(hex)) {
        throw new BadRequestTargetError(`Invalid URI: %${hex}`);
      }
      bytes.push(Number.parseInt(hex, 16));
      i += 2;
    } else {
      bytes.push(char.charCodeAt(0));
    }
  }
  const decoder = new TextDecoder('utf-8', { fatal: true });
  try {
    return decoder.decode(new Uint8Array(bytes));
  } catch {
    throw new BadRequestTargetError('Invalid URI: malformed UTF-8 sequence');
  }
}

/** Percent-decodes a single path segment; `%2F` and `%5C` never reach this point. */
function decodeSegment(segment) {
  return segment.includes('%') ? decodeOctets(segment) : segment;
}

/**
 * Collapses `.` and `..` segments the way the container normalizes the decoded URI, only to
 * find out whether the path escapes the root — in which case the request is rejected.
 */
function escapesRoot(decodedPath) {
  const stack = [];
  for (const segment of decodedPath.split('/')) {
    if (segment === '.' || segment === '') {
      continue;
    }
    if (segment === '..') {
      if (stack.length === 0) {
        return true;
      }
      stack.pop();
    } else {
      stack.push(segment);
    }
  }
  return false;
}

/**
 * Parses a request target into the views the stack works with.
 *
 * @throws {BadRequestTargetError} for a target the container refuses
 */
export function parseRequestTarget(target) {
  for (const char of target) {
    if (!ALLOWED_TARGET_CHARS.has(char)) {
      throw new BadRequestTargetError('Invalid character found in the request target');
    }
  }

  // A request target in absolute form (`GET http://host/path`) is reduced to its path, as the
  // container does before mapping it.
  const absoluteForm = /^[A-Za-z][A-Za-z0-9+.-]*:\/\/[^/?]*/.exec(target);
  const origin = absoluteForm === null ? target : target.slice(absoluteForm[0].length) || '/';

  const queryStart = origin.indexOf('?');
  const rawPath = queryStart === -1 ? origin : origin.slice(0, queryStart);
  const queryString = queryStart === -1 ? null : origin.slice(queryStart + 1);

  if (!rawPath.startsWith('/')) {
    throw new BadRequestTargetError('Invalid URI: the request target must start with a slash');
  }

  // The container decodes the URI before mapping it. An encoded solidus is rejected
  // (`encodedSolidusHandling` defaults to reject), a decoded reverse solidus is rejected
  // (`ALLOW_BACKSLASH` defaults to false), and so is a path that normalizes above the root.
  if (/%2f/i.test(rawPath)) {
    throw new BadRequestTargetError('Invalid URI: the encoded solidus character is not allowed');
  }
  const decodedPath = decodeOctets(rawPath);
  if (decodedPath.includes('\\')) {
    throw new BadRequestTargetError('Invalid URI: the backslash character is not allowed');
  }
  if (decodedPath.includes('\u0000')) {
    throw new BadRequestTargetError('Invalid URI: the encoded null character is not allowed');
  }
  if (escapesRoot(decodedPath)) {
    throw new BadRequestTargetError('Invalid URI: path escapes the root');
  }

  // Spring's `RequestPath`: one element per path segment, each stripped of its path parameters
  // and percent-decoded. Empty segments (repeated or trailing slashes) are kept here so that
  // path patterns fail to match them, which is what the parsed representation does too.
  const segments = rawPath
    .slice(1)
    .split('/')
    .map((segment) => decodeSegment(segment.split(';', 1)[0]));

  return { rawPath, queryString, segments };
}

/** Joins parsed segments back into the path that handler mappings match against. */
export function pathOf(segments) {
  return `/${segments.join('/')}`;
}

/**
 * Query string parsing, as the container does it: `+` stands for a space, values are decoded
 * with UTF-8, and a repeated name keeps every one of its values, in order.
 */
export function parseQuery(queryString) {
  const parameters = new Map();
  if (!queryString) {
    return parameters;
  }
  for (const pair of queryString.split('&')) {
    if (pair.length === 0) {
      continue;
    }
    const separator = pair.indexOf('=');
    const rawName = separator === -1 ? pair : pair.slice(0, separator);
    const rawValue = separator === -1 ? '' : pair.slice(separator + 1);
    let name;
    let value;
    try {
      name = decodeFormValue(rawName);
      value = decodeFormValue(rawValue);
    } catch {
      // The container silently drops parameters it cannot decode.
      continue;
    }
    const existing = parameters.get(name);
    if (existing) {
      existing.push(value);
    } else {
      parameters.set(name, [value]);
    }
  }
  return parameters;
}

function decodeFormValue(text) {
  return decodeOctets(text.replace(/\+/g, ' '));
}

/** Parses an `application/x-www-form-urlencoded` request body into parameters. */
export function parseForm(body) {
  return parseQuery(body);
}

/**
 * Parses the simple fields of a `multipart/form-data` body into parameters, which is what the
 * container does for a servlet with a multipart configuration — file parts stay out of the
 * parameter map. A body it cannot parse yields no parameters at all.
 */
export function parseMultipart(body, boundary) {
  const parameters = new Map();
  if (!boundary) {
    return parameters;
  }
  const delimiter = `--${boundary}`;
  const text = body.toString('latin1');
  const sections = text.split(delimiter);
  for (const section of sections.slice(1, -1)) {
    const separator = section.indexOf('\r\n\r\n');
    if (separator === -1) {
      continue;
    }
    const headers = section.slice(0, separator);
    const disposition = /content-disposition:([^\r\n]*)/i.exec(headers);
    if (disposition === null || /;\s*filename\s*=/i.test(disposition[1])) {
      continue;
    }
    const name = /;\s*name\s*=\s*"([^"]*)"/i.exec(disposition[1]);
    if (name === null) {
      continue;
    }
    // The part body runs to the CRLF that precedes the next delimiter.
    const value = Buffer.from(section.slice(separator + 4, section.length - 2), 'latin1').toString(
      'utf8',
    );
    const existing = parameters.get(name[1]);
    if (existing) {
      existing.push(value);
    } else {
      parameters.set(name[1], [value]);
    }
  }
  return parameters;
}
