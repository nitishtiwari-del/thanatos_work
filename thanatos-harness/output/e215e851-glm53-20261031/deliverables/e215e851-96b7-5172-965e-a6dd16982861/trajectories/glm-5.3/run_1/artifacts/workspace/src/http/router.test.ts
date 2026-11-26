import { Router } from './router';

describe('Router', () => {
  it('registers a handler that matches its method and path', () => {
    const router = new Router();
    const handler = jest.fn();

    router.on({ path: '/api/v1/users/:username', method: 'GET', handler });
    const { match } = router.find('GET', '/api/v1/users/alice');

    expect(match?.params).toEqual({ username: 'alice' });
    match?.handler({} as never);
    expect(handler).toHaveBeenCalled();
  });

  it('prefers the static route over the parameterised one', () => {
    const router = new Router();
    const staticHandler = jest.fn();
    const paramHandler = jest.fn();

    router.on({
      path: '/api/v1/users/:username',
      method: 'GET',
      handler: paramHandler,
    });
    router.on({
      path: '/api/v1/users/user',
      method: 'GET',
      handler: staticHandler,
    });

    expect(router.find('GET', '/api/v1/users/user').match?.handler).toBe(
      staticHandler,
    );
    expect(router.find('GET', '/api/v1/users/alice').match?.handler).toBe(
      paramHandler,
    );
  });

  it('does not match another method registered for the same path', () => {
    const router = new Router();
    router.on({
      path: '/api/v1/users',
      method: 'PATCH',
      handler: () => undefined,
    });

    expect(router.find('POST', '/api/v1/users').match).toBeNull();
    expect(router.find('GET', '/api/v1/users').match).toBeNull();
    expect(router.find('PATCH', '/api/v1/users').match).not.toBeNull();
  });

  it('answers HEAD requests with the GET route', () => {
    const router = new Router();
    const handler = jest.fn();
    router.on({ path: '/api', method: 'GET', handler });

    expect(router.find('HEAD', '/api').match?.handler).toBe(handler);
  });

  it('keeps an explicit HEAD route ahead of the GET fallback', () => {
    const router = new Router();
    const headHandler = jest.fn();
    const getHandler = jest.fn();
    router.on({ path: '/api', method: 'GET', handler: getHandler });
    router.on({ path: '/api', method: 'HEAD', handler: headHandler });

    expect(router.find('HEAD', '/api').match?.handler).toBe(headHandler);
  });

  it('does not tolerate a trailing slash', () => {
    const router = new Router();
    router.on({ path: '/api', method: 'GET', handler: () => undefined });

    expect(router.find('GET', '/api').match).not.toBeNull();
    expect(router.find('GET', '/api/').match).toBeNull();
  });

  it('matches an empty path parameter', () => {
    const router = new Router();
    router.on({
      path: '/api/v1/users/:username',
      method: 'GET',
      handler: () => undefined,
    });

    expect(router.find('GET', '/api/v1/users/').match?.params).toEqual({
      username: '',
    });
    expect(router.find('GET', '/api/v1/users').match).toBeNull();
  });

  it('decodes percent escapes that are not URI reserved', () => {
    const router = new Router();
    router.on({
      path: '/api/v1/users/:username',
      method: 'GET',
      handler: () => undefined,
    });
    router.on({ path: '/api', method: 'GET', handler: () => undefined });

    expect(router.find('GET', '/api/v1/users/ali%63e').match?.params).toEqual({
      username: 'alice',
    });
    expect(router.find('GET', '/%61pi').match).not.toBeNull();
  });

  it('keeps reserved escapes encoded in the matched path', () => {
    const router = new Router();
    router.on({
      path: '/api/v1/users/:username',
      method: 'GET',
      handler: () => undefined,
    });

    expect(router.find('GET', '/api/v1/users%2fuser').match).toBeNull();
  });

  it('decodes a reserved escape inside the captured parameter', () => {
    const router = new Router();
    router.on({
      path: '/api/v1/users/:username',
      method: 'GET',
      handler: () => undefined,
    });

    expect(router.find('GET', '/api/v1/users/ali%2fce').match?.params).toEqual({
      username: 'ali/ce',
    });
  });

  it('matches a wildcard route and captures the rest of the path', () => {
    const router = new Router();
    router.on({
      path: '/api/v1/docs/*',
      method: 'GET',
      handler: () => undefined,
    });

    expect(
      router.find('GET', '/api/v1/docs/swagger-ui.css').match?.params,
    ).toEqual({
      '*': 'swagger-ui.css',
    });
    expect(router.find('GET', '/api/v1/docs/').match?.params).toEqual({
      '*': '',
    });
    expect(router.find('GET', '/api/v1/docs/docs/').match?.params['*']).toBe(
      'docs/',
    );
  });

  it('prefers the longer static prefix over a wildcard', () => {
    const router = new Router();
    const short = jest.fn();
    const long = jest.fn();
    router.on({ path: '/api/v1/docs/*', method: 'GET', handler: short });
    router.on({ path: '/api/v1/docs/docs/*', method: 'GET', handler: long });

    expect(router.find('GET', '/api/v1/docs/docs/').match?.handler).toBe(long);
    expect(
      router.find('GET', '/api/v1/docs/swagger-ui.css').match?.handler,
    ).toBe(short);
  });

  it('matches paths case sensitively', () => {
    const router = new Router();
    router.on({ path: '/api', method: 'GET', handler: () => undefined });

    expect(router.find('GET', '/API').match).toBeNull();
  });

  it('splits the query string and parses it', () => {
    const router = new Router();
    router.on({ path: '/api', method: 'GET', handler: () => undefined });

    const { match } = router.find('GET', '/api?a=1&b=two');
    expect(match?.query).toEqual({ a: '1', b: 'two' });
  });

  it('treats a repeated query key as an array', () => {
    const router = new Router();
    router.on({ path: '/api', method: 'GET', handler: () => undefined });

    expect(router.find('GET', '/api?x=1&x=2').match?.query).toEqual({
      x: ['1', '2'],
    });
  });

  it('ignores the fragment part of a request URL', () => {
    const router = new Router();
    router.on({ path: '/api', method: 'GET', handler: () => undefined });

    expect(router.find('GET', '/api#frag').match).not.toBeNull();
  });

  it('leaves a request with an over-long parameter unrouted', () => {
    const router = new Router();
    router.on({
      path: '/api/v1/users/:username',
      method: 'GET',
      handler: () => undefined,
    });

    expect(
      router.find('GET', `/api/v1/users/${'a'.repeat(100)}`),
    ).not.toBeNull();
    expect(
      router.find('GET', `/api/v1/users/${'a'.repeat(101)}`).match,
    ).toBeNull();
  });

  it('still matches a long wildcard capture', () => {
    const router = new Router();
    router.on({
      path: '/api/v1/docs/*',
      method: 'GET',
      handler: () => undefined,
    });

    const { match } = router.find('GET', `/api/v1/docs/${'a'.repeat(150)}.css`);
    expect(match?.params['*']).toBe(`${'a'.repeat(150)}.css`);
  });

  it('reports a URL with a malformed percent escape', () => {
    const router = new Router();
    router.on({ path: '/api', method: 'GET', handler: () => undefined });

    expect(router.find('GET', '/api')).toEqual({ match: expect.anything() });
    expect(router.find('GET', '/api/v1/users/a%2').badUrl).toBe(
      '/api/v1/users/a%2',
    );
    expect(router.find('GET', '/api/v1/users/a%2').match).toBeNull();
  });

  it('carries the route metadata with the match', () => {
    const router = new Router();
    router.on({
      path: '/api/v1/users',
      method: 'PATCH',
      isPublic: true,
      policyHandlers: [{ handle: () => true }],
      handler: () => undefined,
    });

    const { match } = router.find('PATCH', '/api/v1/users');
    expect(match?.isPublic).toBe(true);
    expect(match?.policyHandlers).toHaveLength(1);
  });
});
