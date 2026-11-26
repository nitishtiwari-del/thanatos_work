/**
 * Response writing for the application layer.
 *
 * Headers set through this module are buffered until the response is actually
 * sent instead of being written onto the raw `ServerResponse` straight away.
 *
 * That is deliberate: handlers which take over the socket themselves - the MCP
 * Streamable HTTP transport hands the raw request/response pair to the MCP SDK
 * - never go through {@link send}, so the CORS, rate limit and content headers
 * are correctly absent from those responses, while the security headers, which
 * are written eagerly, are still present.
 *
 * Buffering also guarantees a stable emission order: eagerly written headers
 * come first, then the buffered ones in insertion order, then the headers Node
 * appends itself (`Date`, `Connection`, `Keep-Alive`).
 */
import type { ServerResponse } from 'http';

const PENDING_HEADERS = Symbol('pendingHeaders');

type ResponseWithPendingHeaders = ServerResponse & {
  [PENDING_HEADERS]?: Record<string, string>;
};

function pendingHeaders(res: ServerResponse): Record<string, string> {
  const target = res as ResponseWithPendingHeaders;
  if (!target[PENDING_HEADERS]) {
    target[PENDING_HEADERS] = {};
  }
  return target[PENDING_HEADERS];
}

/** Buffers a header, lower-casing the name the way the API has always done. */
export function setPendingHeader(
  res: ServerResponse,
  name: string,
  value: string | number,
): void {
  pendingHeaders(res)[name.toLowerCase()] = String(value);
}

/** Reads a buffered header, if it has been set. */
export function getPendingHeader(
  res: ServerResponse,
  name: string,
): string | undefined {
  return pendingHeaders(res)[name.toLowerCase()];
}

/**
 * Writes the status line together with the buffered headers, leaving the
 * response open for a body to be streamed.
 */
export function writeHead(res: ServerResponse, statusCode: number): void {
  res.writeHead(statusCode, pendingHeaders(res));
}

/**
 * Flushes the buffered headers and ends the response.
 *
 * `body` is omitted for responses that must not carry one (204, 304); Node
 * drops it on its own for `HEAD` requests, so the `content-length` announced
 * for a `HEAD` matches the one a `GET` would return.
 */
export function send(
  res: ServerResponse,
  statusCode: number,
  body?: Buffer,
  contentType?: string,
): void {
  if (contentType !== undefined) {
    setPendingHeader(res, 'content-type', contentType);
  }
  if (body !== undefined) {
    setPendingHeader(res, 'content-length', body.length);
  }
  writeHead(res, statusCode);
  res.end(body);
}

/** Sends a JSON payload using the API's canonical content type. */
export function sendJson(
  res: ServerResponse,
  statusCode: number,
  payload: unknown,
): void {
  send(
    res,
    statusCode,
    Buffer.from(JSON.stringify(payload)),
    'application/json; charset=utf-8',
  );
}
