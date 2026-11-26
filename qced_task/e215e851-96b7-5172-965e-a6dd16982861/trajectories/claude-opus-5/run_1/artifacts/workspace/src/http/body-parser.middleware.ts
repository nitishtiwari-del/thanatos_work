import type { Request, RequestHandler, Response } from 'express';
import { parse as parseQuery } from 'fast-querystring';
import secureJsonParse from 'secure-json-parse';

import { StatusCodeError } from './exceptions';
import { setPendingHeader } from './reply';

/** Largest request body accepted, in bytes. */
export const BODY_LIMIT = 1024 * 1024;

/** Methods that are never expected to carry a payload. */
const BODYLESS_METHODS = new Set(['GET', 'HEAD', 'TRACE']);

/** Methods whose payload is parsed when a supported content type is sent. */
const BODYFUL_METHODS = new Set([
  'DELETE',
  'OPTIONS',
  'PATCH',
  'PUT',
  'POST',
  'SEARCH',
]);

type BodyDecoder = (raw: Buffer) => unknown;

const DECODERS: Record<string, BodyDecoder> = {
  'application/json': (raw) => {
    if (raw.length === 0) {
      throw new StatusCodeError(
        400,
        "Body cannot be empty when content-type is set to 'application/json'",
      );
    }
    try {
      return secureJsonParse.parse(raw.toString(), {
        protoAction: 'error',
        constructorAction: 'error',
      });
    } catch {
      throw new StatusCodeError(
        400,
        "Body is not valid JSON but content-type is set to 'application/json'",
      );
    }
  },
  'application/x-www-form-urlencoded': (raw) => parseQuery(raw.toString()),
  'text/plain': (raw) => raw.toString(),
};

const MEDIA_TYPE_PATTERN = /^[\w!#$%&'*+.^`|~-]+\/[\w!#$%&'*+.^`|~-]+$/;

/**
 * Extracts the lower-cased media type from a `content-type` header, or
 * `undefined` when the header is syntactically invalid.
 */
function mediaTypeOf(header: string): string | undefined {
  const mediaType = header.split(';', 1)[0].trim().toLowerCase();
  return MEDIA_TYPE_PATTERN.test(mediaType) ? mediaType : undefined;
}

function hasPayload(req: Request): boolean {
  return (
    req.headers['transfer-encoding'] !== undefined ||
    (req.headers['content-length'] !== undefined &&
      req.headers['content-length'] !== '0')
  );
}

/**
 * Buffers the request payload, enforcing the body limit while streaming so an
 * oversized (or misdeclared) body is rejected without being held in memory.
 */
function readBody(req: Request): Promise<Buffer> {
  const contentLength = Number(req.headers['content-length']);

  return new Promise<Buffer>((resolve, reject) => {
    if (contentLength > BODY_LIMIT) {
      reject(new StatusCodeError(413, 'Request body is too large'));
      return;
    }

    const chunks: Buffer[] = [];
    let receivedLength = 0;

    const onData = (chunk: Buffer): void => {
      receivedLength += chunk.length;
      if (receivedLength > BODY_LIMIT) {
        cleanup();
        reject(new StatusCodeError(413, 'Request body is too large'));
        return;
      }
      chunks.push(chunk);
    };

    const onEnd = (): void => {
      cleanup();
      if (!Number.isNaN(contentLength) && receivedLength !== contentLength) {
        reject(
          new StatusCodeError(
            400,
            'Request body size did not match Content-Length',
          ),
        );
        return;
      }
      resolve(Buffer.concat(chunks));
    };

    const onError = (error: Error): void => {
      cleanup();
      reject(error);
    };

    const cleanup = (): void => {
      req.removeListener('data', onData);
      req.removeListener('end', onEnd);
      req.removeListener('error', onError);
    };

    req.on('data', onData);
    req.on('end', onEnd);
    req.on('error', onError);
    req.resume();
  });
}

/**
 * Request payload parsing.
 *
 * Only `application/json`, `application/x-www-form-urlencoded` and
 * `text/plain` are understood; anything else is refused as an unsupported
 * media type. Payloads that cannot be consumed to the end leave the connection
 * unusable, so those failures close it.
 */
export function bodyParserMiddleware(): RequestHandler {
  return (req: Request, res: Response, next) => {
    if (BODYLESS_METHODS.has(req.method) || !BODYFUL_METHODS.has(req.method)) {
      next();
      return;
    }

    const contentTypeHeader = req.headers['content-type'];

    if (contentTypeHeader === undefined) {
      if (!hasPayload(req)) {
        next();
        return;
      }
      next(new StatusCodeError(415, 'Unsupported Media Type'));
      return;
    }

    const mediaType = mediaTypeOf(contentTypeHeader);
    const decode = mediaType ? DECODERS[mediaType] : undefined;
    if (!decode) {
      next(new StatusCodeError(415, 'Unsupported Media Type'));
      return;
    }

    readBody(req).then(
      (raw) => {
        let body: unknown;
        try {
          body = decode(raw);
        } catch (error) {
          setPendingHeader(res, 'connection', 'close');
          next(error);
          return;
        }
        req.body = body;
        next();
      },
      (error) => {
        setPendingHeader(res, 'connection', 'close');
        next(error);
      },
    );
  };
}
