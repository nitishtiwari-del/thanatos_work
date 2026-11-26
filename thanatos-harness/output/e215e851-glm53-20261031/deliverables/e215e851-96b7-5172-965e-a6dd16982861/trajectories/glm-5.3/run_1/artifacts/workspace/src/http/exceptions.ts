/**
 * HTTP exceptions mirroring the response envelopes the service has always
 * produced: a thrown exception is serialised by the global error handler into
 * the exact same JSON body the previous framework emitted.
 */

type HttpExceptionResponse = string | Record<string, unknown>;

export class HttpException extends Error {
  constructor(
    private readonly response: HttpExceptionResponse,
    private readonly status: number,
  ) {
    super();
    this.initMessage();
    this.name = this.constructor.name;
  }

  private initMessage(): void {
    if (typeof this.response === 'string') {
      this.message = this.response;
    } else if (
      typeof (this.response as { message?: unknown }).message === 'string'
    ) {
      this.message = (this.response as { message: string }).message;
    } else {
      this.message =
        this.constructor.name.match(/[A-Z][a-z]+|[0-9]+/g)?.join(' ') ??
        'Error';
    }
  }

  getResponse(): HttpExceptionResponse {
    return this.response;
  }

  getStatus(): number {
    return this.status;
  }

  /** Builds the JSON body sent to the client. */
  static createBody(
    arg0: unknown,
    arg1: string | undefined,
    statusCode: number,
  ): HttpExceptionResponse {
    if (!arg0) {
      return { message: arg1, statusCode };
    }
    if (
      typeof arg0 === 'string' ||
      Array.isArray(arg0) ||
      typeof arg0 === 'number'
    ) {
      return { message: arg0, error: arg1, statusCode };
    }
    return arg0 as Record<string, unknown>;
  }
}

export class BadRequestException extends HttpException {
  constructor(
    objectOrError?: string | string[] | Record<string, unknown>,
    description = 'Bad Request',
  ) {
    super(HttpException.createBody(objectOrError, description, 400), 400);
  }
}

export class UnauthorizedException extends HttpException {
  constructor(
    objectOrError?: string | Record<string, unknown>,
    description = 'Unauthorized',
  ) {
    super(HttpException.createBody(objectOrError, description, 401), 401);
  }
}

export class ForbiddenException extends HttpException {
  constructor(
    objectOrError?: string | Record<string, unknown>,
    description = 'Forbidden',
  ) {
    super(HttpException.createBody(objectOrError, description, 403), 403);
  }
}

export class NotFoundException extends HttpException {
  constructor(
    objectOrError?: string | Record<string, unknown>,
    description = 'Not Found',
  ) {
    super(HttpException.createBody(objectOrError, description, 404), 404);
  }
}

export class NotAcceptableException extends HttpException {
  constructor(
    objectOrError?: string | Record<string, unknown>,
    description = 'Not Acceptable',
  ) {
    super(HttpException.createBody(objectOrError, description, 406), 406);
  }
}

export class UnsupportedMediaTypeException extends HttpException {
  constructor(
    objectOrError?: string | Record<string, unknown>,
    description = 'Unsupported Media Type',
  ) {
    super(HttpException.createBody(objectOrError, description, 415), 415);
  }
}

export class InternalServerErrorException extends HttpException {
  constructor(
    objectOrError?: string | Record<string, unknown>,
    description = 'Internal Server Error',
  ) {
    super(HttpException.createBody(objectOrError, description, 500), 500);
  }
}

/** Thrown when no route matches a request; the message names method and URL. */
export class RouteNotFoundException extends HttpException {
  constructor(method: string, url: string) {
    super(
      HttpException.createBody(`Cannot ${method} ${url}`, 'Not Found', 404),
      404,
    );
  }
}
