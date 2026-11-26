import type { Logger } from 'winston';

import { HttpException } from './exceptions';
import { Reply } from './reply';

const UNKNOWN_EXCEPTION_MESSAGE = 'Internal server error';

/**
 * Serialises thrown errors the way the framework's exception filter always
 * did: HTTP exceptions keep their response body, errors carrying a status
 * code keep their status and message, and anything else becomes a logged 500.
 */
export function handleError(
  error: unknown,
  reply: Reply,
  logger: Logger,
): void {
  if (reply.headersSent) {
    reply.end();
    return;
  }

  if (error instanceof HttpException) {
    const response = error.getResponse();
    const body =
      typeof response === 'object' && response !== null
        ? response
        : { statusCode: error.getStatus(), message: response };
    reply.status(error.getStatus()).send(body);
    return;
  }

  if (isHttpError(error)) {
    reply.status(error.statusCode).send({
      statusCode: error.statusCode,
      message: error.message,
    });
    return;
  }

  logger.error(error);
  reply.status(500).send({
    statusCode: 500,
    message: UNKNOWN_EXCEPTION_MESSAGE,
  });
}

interface HttpErrorLike {
  statusCode: number;
  message: unknown;
}

/** True for errors shaped like the ones thrown by the body parser, limiter
 * and static file layer, which keep their own status code. */
function isHttpError(error: unknown): error is HttpErrorLike {
  const candidate = error as Partial<HttpErrorLike> | undefined;
  return (
    typeof candidate?.statusCode === 'number' &&
    candidate.statusCode !== 0 &&
    candidate.message !== undefined &&
    candidate.message !== null &&
    candidate.message !== ''
  );
}
