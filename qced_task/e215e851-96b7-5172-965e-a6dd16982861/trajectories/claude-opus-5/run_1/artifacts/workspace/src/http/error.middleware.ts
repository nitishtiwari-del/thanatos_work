import type { ErrorRequestHandler, RequestHandler } from 'express';
import type { Logger } from 'winston';

import { HttpException, NotFoundException } from './exceptions';
import { sendJson } from './reply';

/** Terminal handler for requests that did not resolve to a route. */
export function notFoundMiddleware(): RequestHandler {
  return (req, _res, next) => {
    next(new NotFoundException(`Cannot ${req.method} ${req.originalUrl}`));
  };
}

interface StatusCarryingError {
  statusCode: number;
  message: string;
}

function hasStatusCode(error: unknown): error is StatusCarryingError {
  return (
    typeof error === 'object' &&
    error !== null &&
    typeof (error as StatusCarryingError).statusCode === 'number' &&
    !!(error as StatusCarryingError).message
  );
}

/**
 * Central error handler.
 *
 * Declared exceptions carry their own response envelope. Anything else that
 * knows its status code is reported with that code; the rest is reported as an
 * internal error. Unexpected failures are always logged - never swallowed -
 * and a response that has already started is simply ended.
 */
export function errorMiddleware(logger: Logger): ErrorRequestHandler {
  return (error, _req, res, _next) => {
    if (res.headersSent) {
      logger.error('Error raised after response headers were sent', { error });
      res.end();
      return;
    }

    if (error instanceof HttpException) {
      sendJson(res, error.getStatus(), error.getResponse());
      return;
    }

    if (hasStatusCode(error)) {
      logger.error(error.message, { context: 'ExceptionsHandler' });
      sendJson(res, error.statusCode, {
        statusCode: error.statusCode,
        message: error.message,
      });
      return;
    }

    logger.error(
      error instanceof Error ? (error.stack ?? error.message) : String(error),
      { context: 'ExceptionsHandler' },
    );
    sendJson(res, 500, {
      statusCode: 500,
      message: 'Internal server error',
    });
  };
}
