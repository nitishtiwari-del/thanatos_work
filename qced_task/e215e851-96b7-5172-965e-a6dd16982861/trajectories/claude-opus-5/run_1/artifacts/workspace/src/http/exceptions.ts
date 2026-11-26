/**
 * Minimal HTTP exception hierarchy used across the application.
 *
 * Throwing one of these from a service, guard or route handler lets the
 * central exception middleware turn it into the JSON error envelope the API
 * contract specifies: a string (or string array) message is wrapped together
 * with the status text and the status code, while an object message is sent
 * verbatim.
 */
export class HttpException extends Error {
  constructor(
    private readonly response: string | string[] | Record<string, unknown>,
    private readonly status: number,
  ) {
    super(typeof response === 'string' ? response : JSON.stringify(response));
    this.name = this.constructor.name;
  }

  getStatus(): number {
    return this.status;
  }

  getResponse(): Record<string, unknown> {
    const response = this.response;
    if (typeof response === 'string' || Array.isArray(response)) {
      return { message: response, statusCode: this.status };
    }
    return response;
  }
}

/**
 * Builds the response body for the well known exceptions: when no message is
 * supplied the status text doubles as the message and no `error` key is added,
 * which mirrors the envelope shape the API has always returned.
 */
function createBody(
  message: string | string[] | undefined,
  statusText: string,
  statusCode: number,
): Record<string, unknown> {
  if (!message) {
    return { message: statusText, statusCode };
  }
  return { message, error: statusText, statusCode };
}

export class BadRequestException extends HttpException {
  constructor(message?: string | string[]) {
    super(createBody(message, 'Bad Request', 400), 400);
  }
}

export class UnauthorizedException extends HttpException {
  constructor(message?: string | string[]) {
    super(createBody(message, 'Unauthorized', 401), 401);
  }
}

export class ForbiddenException extends HttpException {
  constructor(message?: string | string[]) {
    super(createBody(message, 'Forbidden', 403), 403);
  }
}

export class NotFoundException extends HttpException {
  constructor(message?: string | string[]) {
    super(createBody(message, 'Not Found', 404), 404);
  }
}

export class NotAcceptableException extends HttpException {
  constructor(message?: string | string[]) {
    super(createBody(message, 'Not Acceptable', 406), 406);
  }
}

/**
 * Errors that carry a status code and a message but no envelope of their own.
 * They are serialised as `{ statusCode, message }`, which is what the
 * framework level failures (body parsing, rate limiting and static file
 * serving) put on the wire.
 */
export class StatusCodeError extends Error {
  constructor(
    readonly statusCode: number,
    message: string,
  ) {
    super(message);
    this.name = this.constructor.name;
  }
}
