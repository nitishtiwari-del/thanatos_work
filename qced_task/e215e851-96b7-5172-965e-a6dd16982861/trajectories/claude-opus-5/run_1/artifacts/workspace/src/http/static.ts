import type { Request, RequestHandler, Response } from 'express';
import { createReadStream, promises as fs, Stats } from 'fs';
import { extname, join, normalize, resolve, sep } from 'path';

import { NotFoundException, StatusCodeError } from './exceptions';
import { send, setPendingHeader, writeHead } from './reply';

const DEFAULT_INDEX = 'index.html';
const RANGE_PREFIX = /^ *bytes=/;
const FALLBACK_CONTENT_TYPE = 'application/octet-stream';

/**
 * Content types for the asset bundles served by this application.
 *
 * The set of files is fixed and ships with the application, so an explicit
 * table is preferred over sniffing: an unknown extension is served as an
 * opaque download rather than as something a browser might execute.
 */
const CONTENT_TYPES: Record<string, string> = {
  '.css': 'text/css',
  '.html': 'text/html',
  '.htm': 'text/html',
  '.js': 'application/javascript',
  '.json': 'application/json',
  '.map': 'application/json',
  '.md': 'text/markdown',
  '.png': 'image/png',
  '.svg': 'image/svg+xml',
  '.txt': 'text/plain',
};

const UTF8_TYPES =
  /^(?:text\/|application\/(?:javascript|json|xml)$|[^/]+\/[^+]+\+(?:json|xml|text)$)/;

interface ByteRange {
  start: number;
  end: number;
}

/** Weak validator built from the file size and modification time. */
function entityTag(stats: Stats): string {
  return `W/"${stats.size.toString(16)}-${stats.mtime.getTime().toString(16)}"`;
}

/** Emits the cache validators and range support advertised for a file. */
function setValidators(
  res: Response,
  lastModified: string,
  etag: string,
): void {
  setPendingHeader(res, 'accept-ranges', 'bytes');
  setPendingHeader(res, 'cache-control', 'public, max-age=0');
  setPendingHeader(res, 'last-modified', lastModified);
  setPendingHeader(res, 'etag', etag);
}

function contentTypeFor(path: string): string {
  const type =
    CONTENT_TYPES[extname(path).toLowerCase()] ?? FALLBACK_CONTENT_TYPE;
  return UTF8_TYPES.test(type) ? `${type}; charset=utf-8` : type;
}

function isConditional(req: Request): boolean {
  return (
    req.headers['if-match'] !== undefined ||
    req.headers['if-none-match'] !== undefined ||
    req.headers['if-modified-since'] !== undefined ||
    req.headers['if-unmodified-since'] !== undefined
  );
}

function matchesTag(header: string, etag: string): boolean {
  if (header.trim() === '*') {
    return true;
  }
  return header
    .split(',')
    .map((candidate) => candidate.trim())
    .some(
      (candidate) =>
        candidate === etag ||
        candidate === `W/${etag}` ||
        `W/${candidate}` === etag,
    );
}

function isPreconditionFailure(
  req: Request,
  etag: string,
  lastModified: string,
): boolean {
  const ifMatch = req.headers['if-match'];
  if (typeof ifMatch === 'string') {
    return !matchesTag(ifMatch, etag);
  }

  const ifUnmodifiedSince = req.headers['if-unmodified-since'];
  if (typeof ifUnmodifiedSince === 'string') {
    const boundary = Date.parse(ifUnmodifiedSince);
    return !Number.isNaN(boundary) && Date.parse(lastModified) > boundary;
  }

  return false;
}

function isNotModified(
  req: Request,
  etag: string,
  lastModified: string,
): boolean {
  const ifNoneMatch = req.headers['if-none-match'];
  if (typeof ifNoneMatch === 'string') {
    return matchesTag(ifNoneMatch, etag);
  }

  const ifModifiedSince = req.headers['if-modified-since'];
  if (typeof ifModifiedSince === 'string') {
    const boundary = Date.parse(ifModifiedSince);
    return !Number.isNaN(boundary) && Date.parse(lastModified) <= boundary;
  }

  return false;
}

/**
 * Parses a single byte range. Multi-range and syntactically broken headers are
 * ignored, so the full representation is served; a range that cannot be
 * satisfied is reported back as such.
 */
function parseRange(
  header: string,
  size: number,
): ByteRange | 'unsatisfiable' | undefined {
  const specs = header.replace(RANGE_PREFIX, '').split(',');
  if (specs.length !== 1) {
    return undefined;
  }

  const [rawStart, rawEnd] = specs[0].split('-');
  let start = Number.parseInt(rawStart, 10);
  let end = Number.parseInt(rawEnd, 10);

  if (Number.isNaN(start)) {
    if (Number.isNaN(end)) {
      return undefined;
    }
    start = Math.max(0, size - end);
    end = size - 1;
  } else if (Number.isNaN(end) || end > size - 1) {
    end = size - 1;
  }

  if (start > end || start < 0) {
    return 'unsatisfiable';
  }

  return { start, end };
}

/** Streams the file to the client, tearing the stream down if the peer leaves. */
function pipeFile(
  res: Response,
  path: string,
  range: ByteRange | undefined,
): Promise<void> {
  return new Promise((resolvePromise, rejectPromise) => {
    const stream = createReadStream(
      path,
      range ? { start: range.start, end: range.end } : undefined,
    );
    const abort = (): void => {
      stream.destroy();
    };

    res.once('close', abort);
    stream.once('error', (error) => {
      res.removeListener('close', abort);
      rejectPromise(error);
    });
    stream.once('end', () => {
      res.removeListener('close', abort);
      resolvePromise();
    });
    stream.pipe(res);
  });
}

async function serveFile(
  req: Request,
  res: Response,
  target: string,
): Promise<void> {
  const notFound = (): NotFoundException =>
    new NotFoundException(`Cannot ${req.method} ${req.originalUrl}`);

  let path = target;
  let stats: Stats;
  try {
    stats = await fs.stat(path);
  } catch {
    throw notFound();
  }

  if (stats.isDirectory()) {
    if (!req.path.endsWith('/')) {
      throw notFound();
    }
    path = join(path, DEFAULT_INDEX);
    try {
      stats = await fs.stat(path);
    } catch {
      throw notFound();
    }
  }

  const lastModified = stats.mtime.toUTCString();
  const etag = entityTag(stats);

  // Representation metadata is only emitted once the request is known to be
  // answered with (part of) the representation: a failed precondition or an
  // unsatisfiable range is reported as a plain error instead.
  if (isConditional(req)) {
    if (isPreconditionFailure(req, etag, lastModified)) {
      throw new StatusCodeError(412, 'Precondition Failed');
    }
    if (isNotModified(req, etag, lastModified)) {
      setValidators(res, lastModified, etag);
      send(res, 304);
      return;
    }
  }

  const rangeHeader = req.headers.range;
  const requestedRange =
    typeof rangeHeader === 'string' && RANGE_PREFIX.test(rangeHeader)
      ? parseRange(rangeHeader, stats.size)
      : undefined;
  if (requestedRange === 'unsatisfiable') {
    throw new StatusCodeError(416, 'Range Not Satisfiable');
  }

  setValidators(res, lastModified, etag);
  setPendingHeader(res, 'content-type', contentTypeFor(path));

  let statusCode = 200;
  if (requestedRange) {
    statusCode = 206;
    setPendingHeader(
      res,
      'content-range',
      `bytes ${requestedRange.start}-${requestedRange.end}/${stats.size}`,
    );
  }

  setPendingHeader(
    res,
    'content-length',
    requestedRange ? requestedRange.end - requestedRange.start + 1 : stats.size,
  );
  writeHead(res, statusCode);

  if (req.method === 'HEAD') {
    res.end();
    return;
  }

  await pipeFile(res, path, requestedRange);
}

/**
 * Serves the files of a directory under a wildcard route.
 *
 * Requests that try to escape the root are refused; missing files fall through
 * to the application's not-found handling so they produce the same envelope as
 * any other unknown URL.
 */
export function staticFilesHandler(root: string): RequestHandler {
  const rootPath = resolve(root);

  return (req: Request, res: Response, next) => {
    let relative: string;
    try {
      relative = decodeURIComponent(req.params[0] ?? '');
    } catch {
      next(new StatusCodeError(403, 'Forbidden'));
      return;
    }

    const target = join(rootPath, normalize(relative));
    if (target !== rootPath && !target.startsWith(rootPath + sep)) {
      next(new StatusCodeError(403, 'Forbidden'));
      return;
    }

    serveFile(req, res, target).catch((error: unknown) => next(error));
  };
}
