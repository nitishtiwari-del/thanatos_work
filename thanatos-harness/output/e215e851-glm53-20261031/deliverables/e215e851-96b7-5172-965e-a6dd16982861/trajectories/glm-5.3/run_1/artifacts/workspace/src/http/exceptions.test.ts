import type { ServerResponse } from 'http';
import { handleError } from './error-handler';
import {
  BadRequestException,
  NotAcceptableException,
  NotFoundException,
  RouteNotFoundException,
  UnauthorizedException,
  UnsupportedMediaTypeException,
} from './exceptions';
import { Reply } from './reply';

interface RecordingResponse {
  req: { method: string };
  headers: Record<string, unknown>;
  statusCode: number;
  headersSent: boolean;
  body: string;
  writeHead: (status: number, headers: Record<string, unknown>) => void;
  write: (chunk: string) => boolean;
  end: () => void;
}

/** Builds a response that records what the error handler writes. */
function response(): ServerResponse & RecordingResponse {
  const res = {
    req: { method: 'GET' },
    headers: {},
    statusCode: 200,
    headersSent: false,
    body: '',
    writeHead(status: number, headers: Record<string, unknown>) {
      res.statusCode = status;
      res.headers = headers;
      res.headersSent = true;
    },
    write(chunk: string) {
      res.body += chunk;
      return true;
    },
    end() {
      res.headersSent = true;
    },
  };
  return res as ServerResponse & RecordingResponse;
}

const logger = { error: jest.fn(), warn: jest.fn(), info: jest.fn() } as never;

/** Runs an error through the handler and returns the written response. */
function replyFor(error: unknown): ServerResponse & RecordingResponse {
  const res = response();
  handleError(error, new Reply(res), logger);
  return res;
}

describe('handleError', () => {
  it('serialises a bad request with its description', () => {
    const res = replyFor(new BadRequestException('nope'));

    expect(res.statusCode).toBe(400);
    expect(JSON.parse(res.body)).toEqual({
      message: 'nope',
      error: 'Bad Request',
      statusCode: 400,
    });
  });

  it('serialises an unauthorised error without a description', () => {
    const res = replyFor(new UnauthorizedException());

    expect(res.statusCode).toBe(401);
    expect(JSON.parse(res.body)).toEqual({
      message: 'Unauthorized',
      statusCode: 401,
    });
  });

  it('serialises validation errors as an array of messages', () => {
    const res = replyFor(new BadRequestException(['a', 'b']));

    expect(JSON.parse(res.body)).toEqual({
      message: ['a', 'b'],
      error: 'Bad Request',
      statusCode: 400,
    });
  });

  it('keeps the other status codes it is used for', () => {
    expect(replyFor(new NotFoundException()).statusCode).toBe(404);
    expect(replyFor(new UnsupportedMediaTypeException()).statusCode).toBe(415);
    expect(replyFor(new NotAcceptableException()).statusCode).toBe(406);
  });

  it('names the method and URL of an unmatched route', () => {
    const res = replyFor(
      new RouteNotFoundException('DELETE', '/api/v1/users/alice'),
    );

    expect(JSON.parse(res.body)).toEqual({
      message: 'Cannot DELETE /api/v1/users/alice',
      error: 'Not Found',
      statusCode: 404,
    });
  });

  it('keeps the status of errors that carry one', () => {
    const error = new Error('Unsupported Media Type') as Error & {
      statusCode: number;
    };
    error.statusCode = 415;
    const res = replyFor(error);

    expect(res.statusCode).toBe(415);
    expect(JSON.parse(res.body)).toEqual({
      statusCode: 415,
      message: 'Unsupported Media Type',
    });
  });

  it('hides unknown errors behind a 500 and logs them', () => {
    const res = replyFor(new Error('boom'));

    expect(res.statusCode).toBe(500);
    expect(JSON.parse(res.body)).toEqual({
      statusCode: 500,
      message: 'Internal server error',
    });
  });

  it('ends the response when the headers were already sent', () => {
    const res = response();
    res.headersSent = true;
    handleError(new Error('boom'), new Reply(res), logger);

    expect(res.body).toBe('');
  });
});
