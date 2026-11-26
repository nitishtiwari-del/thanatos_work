import express, { Express } from 'express';
import request from 'supertest';

import { createSilentLogger } from '../testing/logger';
import { bodyParserMiddleware } from './body-parser.middleware';
import { corsMiddleware } from './cors.middleware';
import { errorMiddleware, notFoundMiddleware } from './error.middleware';
import { parseQueryString } from './query-parser';
import { rateLimitMiddleware } from './rate-limit.middleware';
import { json, RoutePipeline, withPipeline } from './route';
import { securityHeadersMiddleware } from './security-headers.middleware';
import { urlSanitizerMiddleware } from './url-sanitizer.middleware';

/**
 * Builds the real middleware chain around a single echo route, so the request
 * pipeline is exercised end to end over a real socket.
 */
function createTestApp(): Express {
  const app = express();
  app.disable('x-powered-by');
  app.disable('etag');
  app.enable('case sensitive routing');
  app.enable('strict routing');
  app.set('query parser', parseQueryString);

  const pipeline: RoutePipeline = {
    rateLimit: rateLimitMiddleware(),
    parseBody: bodyParserMiddleware(),
  };

  app.use(urlSanitizerMiddleware());
  app.use(corsMiddleware());
  app.use(securityHeadersMiddleware());
  app.post(
    '/echo',
    withPipeline(
      pipeline,
      json(201, (req) => ({ body: req.body })),
    ),
  );
  app.get(
    '/echo',
    withPipeline(
      pipeline,
      json(200, (req) => ({ query: req.query })),
    ),
  );
  app.use(pipeline.parseBody, notFoundMiddleware());
  app.use(errorMiddleware(createSilentLogger()));

  return app;
}

describe('request pipeline', () => {
  const app = createTestApp();

  it('emits the security, CORS and rate limit headers in order', async () => {
    const response = await request(app).get('/echo');

    const names = Object.keys(response.headers);
    expect(names.indexOf('content-security-policy')).toBeLessThan(
      names.indexOf('access-control-allow-origin'),
    );
    expect(names.indexOf('access-control-allow-origin')).toBeLessThan(
      names.indexOf('x-ratelimit-limit'),
    );
    expect(response.headers['x-ratelimit-limit']).toBe('100');
    expect(response.headers['x-powered-by']).toBeUndefined();
    expect(response.headers.etag).toBeUndefined();
  });

  it('answers a strict preflight with the CORS headers only', async () => {
    const response = await request(app)
      .options('/echo')
      .set('Origin', 'http://example.com')
      .set('Access-Control-Request-Method', 'POST')
      .set('Access-Control-Request-Headers', 'content-type');

    expect(response.status).toBe(204);
    expect(response.headers['access-control-allow-methods']).toBe(
      'GET,HEAD,POST',
    );
    expect(response.headers['access-control-allow-headers']).toBe(
      'content-type',
    );
    expect(response.headers.vary).toBe('Access-Control-Request-Headers');
    expect(response.headers['content-security-policy']).toBeUndefined();
  });

  it('rejects an OPTIONS request that is not a preflight', async () => {
    const response = await request(app).options('/echo');

    expect(response.status).toBe(400);
    expect(response.headers['content-type']).toBe('text/plain');
    expect(response.text).toBe('Invalid Preflight Request');
  });

  it('parses a JSON payload', async () => {
    const response = await request(app)
      .post('/echo')
      .set('Content-Type', 'application/json')
      .send('{"a":1}');

    expect(response.status).toBe(201);
    expect(response.body).toEqual({ body: { a: 1 } });
  });

  it('parses a form payload', async () => {
    const response = await request(app)
      .post('/echo')
      .set('Content-Type', 'application/x-www-form-urlencoded')
      .send('a=1&a=2');

    expect(response.body).toEqual({ body: { a: ['1', '2'] } });
  });

  it('refuses an unsupported media type', async () => {
    const response = await request(app)
      .post('/echo')
      .set('Content-Type', 'application/xml')
      .send('<a/>');

    expect(response.status).toBe(415);
    expect(response.body).toEqual({
      statusCode: 415,
      message: 'Unsupported Media Type',
    });
  });

  it('closes the connection when a payload cannot be parsed', async () => {
    const response = await request(app)
      .post('/echo')
      .set('Content-Type', 'application/json')
      .send('{bad');

    expect(response.status).toBe(400);
    expect(response.headers.connection).toBe('close');
    expect(response.body).toEqual({
      statusCode: 400,
      message:
        "Body is not valid JSON but content-type is set to 'application/json'",
    });
  });

  it('rejects an empty JSON payload', async () => {
    const response = await request(app)
      .post('/echo')
      .set('Content-Type', 'application/json');

    expect(response.status).toBe(400);
    expect(response.body.message).toBe(
      "Body cannot be empty when content-type is set to 'application/json'",
    );
  });

  it('parses repeated query parameters into arrays', async () => {
    const response = await request(app).get('/echo?a=1&a=2&b=3');

    expect(response.body).toEqual({ query: { a: ['1', '2'], b: '3' } });
  });

  it('reports an unknown URL without consuming request budget', async () => {
    const response = await request(app).get('/nope');

    expect(response.status).toBe(404);
    expect(response.body).toEqual({
      message: 'Cannot GET /nope',
      error: 'Not Found',
      statusCode: 404,
    });
    expect(response.headers['x-ratelimit-limit']).toBeUndefined();
  });

  it('rejects a URL that cannot be decoded', async () => {
    const response = await request(app).get('/%FF');

    expect(response.status).toBe(400);
    expect(response.body).toEqual({
      error: 'Bad Request',
      code: 'FST_ERR_BAD_URL',
      message: "'/%FF' is not a valid url component",
      statusCode: 400,
    });
  });

  it('routes a percent-encoded path to its decoded route', async () => {
    const response = await request(app).get('/%65cho');

    expect(response.status).toBe(200);
  });
});
