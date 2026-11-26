import request from 'supertest';

import { createApp } from './application';
import { UnauthorizedException } from './exceptions';
import { RateLimiter } from './rate-limit';
import { Router } from './router';

/**
 * Assembles the real pipeline with a small route table, so the request
 * handling itself is exercised end to end.
 */
function app(
  router: Router,
  options: Partial<Parameters<typeof createApp>[0]> = {},
) {
  return createApp({
    router,
    rateLimiter: new RateLimiter(),
    logger: { error: jest.fn(), warn: jest.fn(), info: jest.fn() } as never,
    authenticate: () => Promise.resolve({ id: 1, username: 'alice' }),
    checkPolicies: () => true,
    ...options,
  });
}

function routerWithRoutes() {
  const router = new Router();
  router.on({
    path: '/api',
    method: 'GET',
    isPublic: true,
    handler: (ctx) => ctx.reply.send({ message: 'Welcome to api!' }),
  });
  router.on({
    path: '/api/v1/users/:username',
    method: 'GET',
    handler: (ctx) => ctx.reply.send({ username: ctx.params.username }),
  });
  router.on({
    path: '/api/v1/auth/login',
    method: 'POST',
    isPublic: true,
    bodyDto: class LoginPayload {
      username: string;
      password: string;
    },
    handler: (ctx) => ctx.reply.status(201).send({ ok: true, body: ctx.body }),
  });
  router.on({
    path: '/api/v1/broken',
    method: 'GET',
    isPublic: true,
    handler: () => {
      throw new Error('boom');
    },
  });
  return router;
}

describe('createApp', () => {
  it('serves a public route with the security headers', async () => {
    const response = await request(app(routerWithRoutes()))
      .get('/api')
      .expect(200);

    expect(response.body).toEqual({ message: 'Welcome to api!' });
    expect(response.headers['content-type']).toBe(
      'application/json; charset=utf-8',
    );
    expect(response.headers['content-security-policy']).toContain(
      "default-src 'self'",
    );
    expect(response.headers['access-control-allow-origin']).toBe('*');
    expect(response.headers['x-ratelimit-limit']).toBe('100');
  });

  it('does not set the x-powered-by header', async () => {
    const response = await request(app(routerWithRoutes())).get('/api');
    expect(response.headers['x-powered-by']).toBeUndefined();
  });

  it('passes the authenticated user to a protected route', async () => {
    const response = await request(app(routerWithRoutes()))
      .get('/api/v1/users/alice')
      .expect(200);

    expect(response.body).toEqual({ username: 'alice' });
  });

  it('answers 401 when authentication fails', async () => {
    const router = routerWithRoutes();
    const application = app(router, {
      authenticate: () => Promise.reject(new UnauthorizedException()),
    });

    const response = await request(application)
      .get('/api/v1/users/alice')
      .expect(401);
    expect(response.body).toEqual({ message: 'Unauthorized', statusCode: 401 });
  });

  it('answers 404 for an unrouted path', async () => {
    const response = await request(app(routerWithRoutes()))
      .get('/api/nope')
      .expect(404);

    expect(response.body).toEqual({
      message: 'Cannot GET /api/nope',
      error: 'Not Found',
      statusCode: 404,
    });
  });

  it('does not add rate limit headers to a 404', async () => {
    const response = await request(app(routerWithRoutes())).get('/api/nope');
    expect(response.headers['x-ratelimit-limit']).toBeUndefined();
  });

  it('answers a preflight with 204 and no security headers', async () => {
    const response = await request(app(routerWithRoutes()))
      .options('/api/v1/users/alice')
      .set('Origin', 'http://example.com')
      .set('Access-Control-Request-Method', 'GET')
      .expect(204);

    expect(response.headers['access-control-allow-methods']).toBe(
      'GET,HEAD,POST',
    );
    expect(response.headers['content-length']).toBe('0');
  });

  it('answers a preflight without the required headers with 400', async () => {
    const response = await request(app(routerWithRoutes()))
      .options('/api/v1/users/alice')
      .set('Origin', 'http://example.com')
      .expect(400);

    expect(response.headers['content-type']).toBe('text/plain');
    expect(response.text).toBe('Invalid Preflight Request');
  });

  it('rejects a malformed JSON body with the framework envelope', async () => {
    const response = await request(app(routerWithRoutes()))
      .post('/api/v1/auth/login')
      .set('Content-Type', 'application/json')
      .send('{"username":')
      .expect(400);

    expect(response.body).toEqual({
      statusCode: 400,
      message:
        "Body is not valid JSON but content-type is set to 'application/json'",
    });
    expect(response.headers['connection']).toBe('close');
  });

  it('rejects an unsupported content type with 415', async () => {
    const response = await request(app(routerWithRoutes()))
      .post('/api/v1/auth/login')
      .set('Content-Type', 'application/xml')
      .send('<a/>')
      .expect(415);

    expect(response.body).toEqual({
      statusCode: 415,
      message: 'Unsupported Media Type',
    });
  });

  it('answers a body longer than the limit with 413', async () => {
    const response = await request(app(routerWithRoutes()))
      .post('/api/v1/auth/login')
      .set('Content-Type', 'application/json')
      .send('{"x":"' + 'a'.repeat(1_048_577) + '"}')
      .expect(413);

    expect(response.body).toEqual({
      statusCode: 413,
      message: 'Request body is too large',
    });
  });

  it('reports a URL that cannot be decoded before any framework header', async () => {
    const response = await request(app(routerWithRoutes())).get(
      '/api/v1/users/a%2',
    );

    expect(response.status).toBe(400);
    expect(response.headers['content-type']).toBe('application/json');
    expect(response.body).toEqual({
      error: 'Bad Request',
      code: 'FST_ERR_BAD_URL',
      message: `'/api/v1/users/a%2' is not a valid url component`,
      statusCode: 400,
    });
    // No security or cross-origin header is set on this socket-level answer.
    expect(response.headers['content-security-policy']).toBeUndefined();
    expect(response.headers['access-control-allow-origin']).toBeUndefined();
  });

  it('hides an unexpected error behind a 500', async () => {
    const response = await request(app(routerWithRoutes()))
      .get('/api/v1/broken')
      .expect(500);

    expect(response.body).toEqual({
      statusCode: 500,
      message: 'Internal server error',
    });
  });

  it('answers 429 once the client exceeds the limit', async () => {
    const router = routerWithRoutes();
    const application = app(router);

    for (let i = 0; i < 100; i++) {
      await request(application).get('/api').expect(200);
    }

    const response = await request(application).get('/api').expect(429);
    expect(response.body.statusCode).toBe(429);
    expect(response.body.message).toMatch(/^Rate limit exceeded, retry in/);
    expect(response.headers['x-ratelimit-remaining']).toBe('0');
    expect(Number(response.headers['retry-after'])).toBeGreaterThan(0);
  });

  it('serves a HEAD request through its GET route', async () => {
    const response = await request(app(routerWithRoutes()))
      .head('/api')
      .expect(200);
    expect(response.headers['content-length']).toBeDefined();
    expect(response.body).toEqual({});
  });
});
