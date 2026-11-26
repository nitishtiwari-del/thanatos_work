import type { IncomingMessage, ServerResponse } from 'http';
import { handleCors } from './cors';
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

/** Builds a response that records what the reply writes. */
function response(method: string): ServerResponse & RecordingResponse {
  const res = {
    req: { method },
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

function request(method: string, headers: Record<string, string> = {}) {
  return { method, headers } as unknown as IncomingMessage;
}

describe('handleCors', () => {
  it('allows any origin and lets the request continue', () => {
    const res = response('GET');
    const reply = new Reply(res);

    expect(handleCors(request('GET'), reply)).toBe(false);
    expect(reply.getHeader('access-control-allow-origin')).toBe('*');
    expect(res.headersSent).toBe(false);
  });

  it('answers a preflight with 204 and the allowed methods', () => {
    const res = response('OPTIONS');
    const reply = new Reply(res);

    expect(
      handleCors(
        request('OPTIONS', {
          origin: 'http://example.com',
          'access-control-request-method': 'GET',
        }),
        reply,
      ),
    ).toBe(true);

    expect(res.statusCode).toBe(204);
    expect(res.headers['access-control-allow-methods']).toBe('GET,HEAD,POST');
    expect(res.headers['content-length']).toBe('0');
  });

  it('mirrors the requested headers on a preflight', () => {
    const res = response('OPTIONS');
    const reply = new Reply(res);

    handleCors(
      request('OPTIONS', {
        origin: 'http://example.com',
        'access-control-request-method': 'POST',
        'access-control-request-headers': 'content-type,x-custom',
      }),
      reply,
    );

    expect(res.headers['access-control-allow-headers']).toBe(
      'content-type,x-custom',
    );
    expect(res.headers['vary']).toBe('Access-Control-Request-Headers');
  });

  it('rejects a preflight without the request method header', () => {
    const res = response('OPTIONS');
    const reply = new Reply(res);

    expect(
      handleCors(request('OPTIONS', { origin: 'http://example.com' }), reply),
    ).toBe(true);

    expect(res.statusCode).toBe(400);
    expect(res.headers['content-type']).toBe('text/plain');
    expect(res.body).toBe('Invalid Preflight Request');
  });

  it('rejects a preflight without an origin', () => {
    const res = response('OPTIONS');
    const reply = new Reply(res);

    expect(
      handleCors(
        request('OPTIONS', { 'access-control-request-method': 'GET' }),
        reply,
      ),
    ).toBe(true);

    expect(res.statusCode).toBe(400);
    expect(res.headers['access-control-allow-origin']).toBe('*');
  });

  it('ignores a non-OPTIONS request without the preflight headers', () => {
    const res = response('POST');
    const reply = new Reply(res);

    expect(handleCors(request('POST'), reply)).toBe(false);
    expect(res.headersSent).toBe(false);
  });
});
