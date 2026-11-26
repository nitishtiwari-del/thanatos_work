import type { IncomingMessage } from 'http';

import { parse as parseQuerystring } from 'fast-querystring';
import { parse as parseSecureJson } from 'secure-json-parse';

/**
 * Body parsing errors carry their own status code, so the global error handler
 * keeps the status and serialises `{ statusCode, message }`.
 */
export class BodyParserError extends Error {
  constructor(
    readonly statusCode: number,
    message: string,
    /**
     * Set when the client may still be sending data: the connection is then
     * closed, which is what the socket-level response always did.
     */
    readonly closesConnection: boolean = false,
  ) {
    super(message);
    this.name = 'Error';
  }
}

const EMPTY_JSON_BODY_MESSAGE =
  "Body cannot be empty when content-type is set to 'application/json'";
const INVALID_JSON_BODY_MESSAGE =
  "Body is not valid JSON but content-type is set to 'application/json'";
const UNSUPPORTED_MEDIA_TYPE_MESSAGE = 'Unsupported Media Type';
const BODY_TOO_LARGE_MESSAGE = 'Request body is too large';
const CONTENT_LENGTH_MISMATCH_MESSAGE =
  'Request body size did not match Content-Length';

const BODY_LIMIT_BYTES = 1_048_576;

type BodyParser = (body: string) => unknown;

/**
 * Reads and parses request bodies with the behaviour clients saw before:
 * only `application/json`, `text/plain` and `application/x-www-form-urlencoded`
 * are understood, anything else answers 415. JSON is parsed without allowing
 * prototype or constructor pollution, empty JSON bodies answer 400, and bodies
 * above one megabyte answer 413.
 */
export function parseBody(
  req: IncomingMessage,
  onParsed: (body: unknown) => void,
  onError: (error: BodyParserError) => void,
): void {
  const resolved = resolveBodyParser(req);

  if (resolved.parser === null) {
    // Nothing has been read from the socket yet, so the connection survives.
    onError(new BodyParserError(415, UNSUPPORTED_MEDIA_TYPE_MESSAGE));
    return;
  }
  if (resolved.emptyBody) {
    onParsed(undefined);
    return;
  }

  readBody(
    req,
    (body) => {
      try {
        onParsed(resolved.parser?.(body));
      } catch (error) {
        onError(
          error instanceof BodyParserError
            ? error
            : new BodyParserError(400, INVALID_JSON_BODY_MESSAGE, true),
        );
      }
    },
    onError,
  );
}

export interface ResolvedBodyParser {
  /** Null when no parser understands the request's content type. */
  parser: ((body: string) => unknown) | null;
  /** True when the request carries no body to read. */
  emptyBody: boolean;
}

/**
 * Resolves the parser a request needs without reading from the socket, so the
 * caller can answer with 404 before consuming anything when no route matched
 * and no parser exists.
 */
export function resolveBodyParser(req: IncomingMessage): ResolvedBodyParser {
  const contentTypeHeader = req.headers['content-type'];

  if (contentTypeHeader === undefined) {
    const contentLength = req.headers['content-length'];
    const transferEncoding = req.headers['transfer-encoding'];
    const emptyBody =
      transferEncoding === undefined &&
      (contentLength === undefined || contentLength === '0');
    if (emptyBody) {
      return { parser: (body) => body, emptyBody: true };
    }
    return { parser: null, emptyBody: false };
  }

  const contentType = parseContentType(contentTypeHeader);
  const parser = findParser(contentType);
  if (parser === undefined) {
    return { parser: null, emptyBody: false };
  }
  return { parser, emptyBody: false };
}

function parseContentType(header: string): string {
  const mediaType = header.split(';', 1)[0].trim().toLowerCase();
  const [type, subtype] = mediaType.split('/');
  if (
    type === undefined ||
    subtype === undefined ||
    type === '' ||
    subtype === ''
  ) {
    return '';
  }
  return `${type}/${subtype.trim()}`;
}

function findParser(contentType: string): BodyParser | undefined {
  switch (contentType) {
    case 'application/json':
      return (body: string) => {
        if (body.length === 0) {
          throw new BodyParserError(400, EMPTY_JSON_BODY_MESSAGE, true);
        }
        return parseSecureJson(body, {
          protoAction: 'error',
          constructorAction: 'error',
        });
      };
    case 'text/plain':
      return (body: string) => body;
    case 'application/x-www-form-urlencoded':
      return (body: string) => parseQuerystring(body);
    default:
      return undefined;
  }
}

function readBody(
  req: IncomingMessage,
  onRead: (body: string) => void,
  onError: (error: BodyParserError) => void,
): void {
  const declaredLength = Number(req.headers['content-length']);
  if (declaredLength > BODY_LIMIT_BYTES) {
    onError(new BodyParserError(413, BODY_TOO_LARGE_MESSAGE, true));
    return;
  }

  let receivedLength = 0;
  let body = '';
  let settled = false;

  const fail = (error: BodyParserError): void => {
    if (settled) {
      return;
    }
    settled = true;
    req.removeListener('data', onData);
    req.removeListener('end', onEnd);
    req.removeListener('error', onErrorEvent);
    onError(error);
  };

  function onData(chunk: string): void {
    if (settled) {
      return;
    }
    receivedLength += Buffer.byteLength(chunk);
    if (receivedLength > BODY_LIMIT_BYTES) {
      fail(new BodyParserError(413, BODY_TOO_LARGE_MESSAGE, true));
      return;
    }
    body += chunk;
  }

  function onEnd(): void {
    if (settled) {
      return;
    }
    if (!Number.isNaN(declaredLength) && receivedLength !== declaredLength) {
      fail(new BodyParserError(400, CONTENT_LENGTH_MISMATCH_MESSAGE, true));
      return;
    }
    settled = true;
    req.removeListener('data', onData);
    req.removeListener('error', onErrorEvent);
    onRead(body);
  }

  function onErrorEvent(error: Error): void {
    if (settled) {
      return;
    }
    fail(new BodyParserError(400, error.message, true));
  }

  req.setEncoding('utf8');
  req.on('data', onData);
  req.on('end', onEnd);
  req.on('error', onErrorEvent);
}
