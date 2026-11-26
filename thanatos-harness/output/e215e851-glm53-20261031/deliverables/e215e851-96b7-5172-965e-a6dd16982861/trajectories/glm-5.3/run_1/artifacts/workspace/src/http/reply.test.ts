import type { ServerResponse } from 'http';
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
function response(method = 'GET'): ServerResponse & RecordingResponse {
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

describe('Reply', () => {
  it('serialises objects as JSON with the default content type', () => {
    const res = response();
    new Reply(res).send({ message: 'hi' });

    expect(res.statusCode).toBe(200);
    expect(res.headers['content-type']).toBe('application/json; charset=utf-8');
    expect(res.headers['content-length']).toBe('16');
    expect(res.body).toBe('{"message":"hi"}');
  });

  it('keeps the content type the caller chose', () => {
    const res = response();
    new Reply(res).type('text/html').send('<html></html>');

    expect(res.headers['content-type']).toBe('text/html');
  });

  it('appends the charset to a JSON content type', () => {
    const res = response();
    new Reply(res).type('application/json').send('{"a":1}');

    expect(res.headers['content-type']).toBe('application/json; charset=utf-8');
  });

  it('falls back to plain text for a string without a content type', () => {
    const res = response();
    new Reply(res).send('plain');

    expect(res.headers['content-type']).toBe('text/plain; charset=utf-8');
  });

  it('emits the headers in insertion order', () => {
    const res = response();
    const reply = new Reply(res);
    reply.header('x-ratelimit-limit', 100).header('x-ratelimit-remaining', 99);
    reply.status(429).send({ statusCode: 429, message: 'nope' });

    expect(res.statusCode).toBe(429);
    expect(Object.keys(res.headers)).toEqual([
      'x-ratelimit-limit',
      'x-ratelimit-remaining',
      'content-type',
      'content-length',
    ]);
  });

  it('keeps a body length for a HEAD request', () => {
    const res = response('HEAD');
    new Reply(res).send({ message: 'hi' });

    expect(res.headers['content-length']).toBe('16');
  });

  it('sends an empty body for an undefined payload', () => {
    const res = response();
    new Reply(res).send();

    expect(res.headers['content-length']).toBe('0');
  });

  it('lower cases every header name', () => {
    const res = response();
    const reply = new Reply(res);
    reply.header('Access-Control-Allow-Origin', '*');
    reply.send({});

    expect(Object.keys(res.headers)).toContain('access-control-allow-origin');
  });

  it('overwrites a header set earlier', () => {
    const res = response();
    const reply = new Reply(res);
    reply.header('x-ratelimit-remaining', 5).header('x-ratelimit-remaining', 0);
    reply.send({});

    expect(res.headers['x-ratelimit-remaining']).toBe(0);
    expect(Object.keys(res.headers)).toEqual([
      'x-ratelimit-remaining',
      'content-type',
      'content-length',
    ]);
  });
});
