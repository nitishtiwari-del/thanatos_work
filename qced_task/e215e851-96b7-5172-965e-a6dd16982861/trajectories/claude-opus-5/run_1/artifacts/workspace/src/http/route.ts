import type { Request, RequestHandler, Response } from 'express';

import { sendJson } from './reply';

/**
 * Middleware every registered route runs before its own handlers.
 *
 * Keeping these out of the global chain is what makes requests that do not
 * resolve to a route behave differently from the ones that do.
 */
export interface RoutePipeline {
  rateLimit: RequestHandler;
  parseBody: RequestHandler;
}

/** Prefixes a route's handlers with the shared per-route middleware. */
export function withPipeline(
  pipeline: RoutePipeline,
  ...handlers: RequestHandler[]
): RequestHandler[] {
  return [pipeline.rateLimit, pipeline.parseBody, ...handlers];
}

type RouteHandler = (req: Request, res: Response) => unknown | Promise<unknown>;

/**
 * Adapts a value-returning handler to Express, serialising the resolved value
 * as JSON with the given status code and routing rejections to the error
 * middleware. Handlers that write the response themselves are left alone.
 */
export function json(
  statusCode: number,
  handler: RouteHandler,
): RequestHandler {
  return (req, res, next) => {
    Promise.resolve()
      .then(() => handler(req, res))
      .then((payload) => {
        if (!res.headersSent) {
          sendJson(res, statusCode, payload);
        }
      })
      .catch(next);
  };
}

/**
 * Adapts a handler that takes over the response itself (streaming, protocol
 * bridges) so rejections still reach the error middleware.
 */
export function raw(handler: RouteHandler): RequestHandler {
  return (req, res, next) => {
    Promise.resolve()
      .then(() => handler(req, res))
      .catch(next);
  };
}
