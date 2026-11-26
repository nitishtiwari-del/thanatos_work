import type { IncomingMessage } from 'http';

import { parseBody, resolveBodyParser } from './body-parser';
import { safeDecodeUri, safeDecodeUriComponent } from './url';

/**
 * Builds a request stub whose body chunks are emitted once the caller uses
 * `emit`, the same way Node raises the events on a real socket.
 */
function request(headers: Record<string, string>) {
  const handlers: Record<string, Array<(value?: unknown) => void>> = {};
  return {
    headers,
    setEncoding: jest.fn(),
    on(event: string, handler: (value?: unknown) => void) {
      handlers[event] = [...(handlers[event] ?? []), handler];
    },
    removeListener(event: string, handler: (value?: unknown) => void) {
      handlers[event] = (handlers[event] ?? []).filter(
        (existing) => existing !== handler,
      );
    },
    emit(event: string, value?: unknown) {
      (handlers[event] ?? []).forEach((handler) => handler(value));
    },
  } as unknown as IncomingMessage & {
    emit: (event: string, value?: unknown) => void;
  };
}

/** Reads a body through the parser and settles with its result or error. */
function act(
  req: IncomingMessage & { emit: (event: string, value?: unknown) => void },
) {
  return new Promise<unknown>((resolve, reject) => {
    parseBody(req, resolve, reject);
  });
}

describe('parseBody', () => {
  it('parses a JSON body', async () => {
    const req = request({ 'content-type': 'application/json' });
    const promise = act(req);
    req.emit('data', '{"a":1}');
    req.emit('end');
    await expect(promise).resolves.toEqual({ a: 1 });
  });

  it('keeps urlencoded bodies as objects', async () => {
    const req = request({
      'content-type': 'application/x-www-form-urlencoded',
    });
    const promise = act(req);
    req.emit('data', 'username=alice&password=password123');
    req.emit('end');
    await expect(promise).resolves.toEqual({
      username: 'alice',
      password: 'password123',
    });
  });

  it('keeps text bodies as strings', async () => {
    const req = request({ 'content-type': 'text/plain' });
    const promise = act(req);
    req.emit('data', 'raw text');
    req.emit('end');
    await expect(promise).resolves.toBe('raw text');
  });

  it('rejects a JSON body it cannot parse', async () => {
    const req = request({ 'content-type': 'application/json' });
    const promise = act(req);
    req.emit('data', '{"username":');
    req.emit('end');
    await expect(promise).rejects.toMatchObject({
      statusCode: 400,
      message:
        "Body is not valid JSON but content-type is set to 'application/json'",
      closesConnection: true,
    });
  });

  it('rejects an empty JSON body', async () => {
    const req = request({ 'content-type': 'application/json' });
    const promise = act(req);
    req.emit('end');
    await expect(promise).rejects.toMatchObject({
      statusCode: 400,
      message:
        "Body cannot be empty when content-type is set to 'application/json'",
    });
  });

  it('rejects a prototype poisoning body', async () => {
    const req = request({ 'content-type': 'application/json' });
    const promise = act(req);
    req.emit('data', '{"username":"alice","__proto__":{"polluted":true}}');
    req.emit('end');
    await expect(promise).rejects.toMatchObject({ statusCode: 400 });
  });

  it('rejects an unknown content type', async () => {
    const req = request({ 'content-type': 'application/xml' });
    const promise = act(req);
    req.emit('data', '<a/>');
    req.emit('end');
    await expect(promise).rejects.toMatchObject({
      statusCode: 415,
      closesConnection: false,
    });
  });

  it('rejects a body larger than one megabyte', async () => {
    const req = request({ 'content-type': 'application/json' });
    const promise = act(req);
    req.emit('data', 'x'.repeat(1_048_577));
    await expect(promise).rejects.toMatchObject({
      statusCode: 413,
      message: 'Request body is too large',
    });
  });

  it('reports a mismatching content length', async () => {
    const req = request({
      'content-type': 'application/json',
      'content-length': '3',
    });
    const promise = act(req);
    req.emit('data', 'abcd');
    req.emit('end');
    await expect(promise).rejects.toMatchObject({
      statusCode: 400,
      message: 'Request body size did not match Content-Length',
    });
  });

  it('ignores a request that carries no body at all', async () => {
    const req = request({});
    const promise = act(req);
    req.emit('end');
    await expect(promise).resolves.toBeUndefined();
  });

  it('resolves no parser for an unknown content type', () => {
    expect(
      resolveBodyParser(request({ 'content-type': 'application/xml' })).parser,
    ).toBeNull();
    expect(
      resolveBodyParser(request({ 'content-type': 'application/json' })).parser,
    ).not.toBeNull();
  });

  it('reports a bodyless request without reading it', () => {
    expect(resolveBodyParser(request({})).emptyBody).toBe(true);
    expect(
      resolveBodyParser(request({ 'content-length': '0' })).emptyBody,
    ).toBe(true);
    expect(
      resolveBodyParser(request({ 'content-length': '3' })).emptyBody,
    ).toBe(false);
  });

  it('ignores the parameters of a content type', () => {
    const resolved = resolveBodyParser(
      request({ 'content-type': 'application/json; charset=utf-8' }),
    );
    expect(resolved.parser).not.toBeNull();
  });
});

describe('safeDecodeUri', () => {
  it('decodes unreserved escapes', () => {
    expect(safeDecodeUri('/%61pi')).toEqual({
      path: '/api',
      querystring: '',
      shouldDecodeParam: false,
    });
  });

  it('keeps reserved escapes encoded in the matched path', () => {
    expect(safeDecodeUri('/api%2f').path).toBe('/api%2f');
    expect(safeDecodeUri('/api%2f').shouldDecodeParam).toBe(true);
  });

  it('splits the query string', () => {
    expect(safeDecodeUri('/api?a=1&b=%2f').querystring).toBe('a=1&b=%2f');
  });
});

describe('safeDecodeUriComponent', () => {
  it('decodes reserved escapes inside a parameter', () => {
    expect(safeDecodeUriComponent('ali%2fce')).toBe('ali/ce');
  });

  it('leaves a value without escapes alone', () => {
    expect(safeDecodeUriComponent('alice')).toBe('alice');
  });
});
