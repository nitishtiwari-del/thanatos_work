import express, {
  type Express,
  type NextFunction,
  type Request,
  type Response,
} from 'express';
import helmet from 'helmet';
import serveStatic from 'serve-static';
import type { Logger } from 'winston';

import { BodyParserError, parseBody, resolveBodyParser } from './body-parser';
import { handleCors } from './cors';
import { handleError } from './error-handler';
import { RouteNotFoundException } from './exceptions';
import { RateLimiter } from './rate-limit';
import { Reply } from './reply';
import {
  type PolicyHandler,
  type RequestContext,
  type RouteMatch,
  Router,
} from './router';
import { validateBody } from './validation';

/** Methods whose request body is parsed. */
const BODY_METHODS = new Set(['DELETE', 'OPTIONS', 'PATCH', 'PUT', 'POST']);

/** Per-request state, shared between the pipeline stages. */
export interface RequestState {
  reply: Reply;
  route: RouteMatch | null;
}

/** Dependencies the request pipeline needs. */
export interface PipelineOptions {
  router: Router;
  rateLimiter: RateLimiter;
  logger: Logger;
  /**
   * Directory served as the front-end build output in production. Requests
   * that no file matches fall through to the API routes, as before.
   */
  uiRoot?: string;
  /** Resolves the authenticated user for a request, or fails with 401. */
  authenticate: (req: Request) => Promise<object>;
  /** Runs the CASL policy handlers attached to a route. */
  checkPolicies: (user: object, handlers: PolicyHandler[]) => void;
}

/**
 * Assembles the Express application. Express provides the HTTP plumbing and
 * the middleware pipeline; the route table preserves the matching semantics
 * the service has always exposed, and the reply object keeps the header
 * emission order clients observed.
 */
export function createApp(options: PipelineOptions): Express {
  const { router, rateLimiter, logger, authenticate, checkPolicies } = options;

  const app = express();
  app.disable('x-powered-by');
  app.disable('etag');

  if (options.uiRoot !== undefined) {
    app.use(serveStatic(options.uiRoot));
  }

  // The route lookup happens before anything else: a request whose URL cannot
  // be decoded is answered before any framework header is set, and the lookup
  // decides whether the limiter below counts the request.
  app.use((req: Request, res: Response, next: NextFunction) => {
    const state: RequestState = { reply: new Reply(res), route: null };
    Object.assign(res.locals, { state });

    const { match, badUrl } = router.find(
      req.method ?? 'GET',
      req.originalUrl ?? req.url ?? '/',
    );
    if (badUrl !== undefined) {
      replyBadUrl(res, badUrl);
      return;
    }
    state.route = match;

    if (handleCors(req, state.reply)) {
      return;
    }
    next();
  });

  app.use(
    helmet({
      contentSecurityPolicy: {
        directives: {
          'script-src-attr': ["'unsafe-inline'"],
        },
      },
    }),
  );

  app.use((req: Request, res: Response, next: NextFunction) => {
    const state = res.locals.state as RequestState;
    if (state.route === null) {
      next();
      return;
    }
    const error = rateLimiter.consume(req, state.reply);
    if (error !== null) {
      next(error);
      return;
    }
    next();
  });

  app.use(createDispatcher({ authenticate, checkPolicies }));

  app.use(
    (error: unknown, req: Request, res: Response, next: NextFunction): void => {
      if (res.headersSent) {
        next(error);
        return;
      }
      const state = res.locals.state as RequestState | undefined;
      handleError(error, state?.reply ?? new Reply(res), logger);
    },
  );

  return app;
}

/**
 * Answers a request whose URL cannot be decoded. The response is written on
 * the socket, so it carries no framework headers.
 */
function replyBadUrl(res: Response, url: string): void {
  const body = JSON.stringify({
    error: 'Bad Request',
    code: 'FST_ERR_BAD_URL',
    message: `'${url}' is not a valid url component`,
    statusCode: 400,
  });
  res.writeHead(400, {
    'Content-Type': 'application/json',
    'Content-Length': Buffer.byteLength(body),
  });
  res.end(body);
}

/**
 * Builds the middleware that turns a matched route into a response: it parses
 * the request body, resolves the authenticated user, applies the route's
 * policies, validates the body against its DTO and runs the handler.
 */
function createDispatcher(options: {
  authenticate: (req: Request) => Promise<object>;
  checkPolicies: (user: object, handlers: PolicyHandler[]) => void;
}) {
  const { authenticate, checkPolicies } = options;

  return (req: Request, res: Response, next: NextFunction): void => {
    const state = res.locals.state as RequestState;
    const { reply, route } = state;

    const ctx: RequestContext = {
      req,
      reply,
      url: req.originalUrl ?? req.url ?? '',
      params: route?.params ?? {},
      query: route?.query ?? {},
      body: undefined,
    };

    const fail = (error: unknown): void => {
      if (error instanceof BodyParserError && error.closesConnection) {
        // The client may still be sending data, so the connection is closed.
        reply.header('connection', 'close');
      }
      next(error);
    };

    const notFound = (): void => {
      next(new RouteNotFoundException(req.method ?? 'GET', ctx.url));
    };

    const runMatched = (matched: RouteMatch): void => {
      void run(ctx, matched, { authenticate, checkPolicies }).then(
        () => undefined,
        (error: unknown) => fail(error),
      );
    };

    if (route !== null) {
      // Requests that carry no body never wait for one.
      if (!BODY_METHODS.has(req.method ?? '')) {
        runMatched(route);
        return;
      }

      const resolved = resolveBodyParser(req);
      if (resolved.parser === null) {
        // Nothing has been read from the socket yet, so the connection survives.
        fail(new BodyParserError(415, 'Unsupported Media Type'));
        return;
      }

      parseBody(
        req,
        (body) => {
          ctx.body = body;
          runMatched(route);
        },
        fail,
      );
      return;
    }

    // No route matched: the body of a recognised content type is still parsed,
    // because a broken body answers with the parsing error rather than 404.
    if (!BODY_METHODS.has(req.method ?? '')) {
      notFound();
      return;
    }

    const resolved = resolveBodyParser(req);
    if (resolved.parser === null) {
      notFound();
      return;
    }

    parseBody(
      req,
      (body) => {
        ctx.body = body;
        notFound();
      },
      fail,
    );
  };
}

/** Runs the guard chain and then the route handler. */
async function run(
  ctx: RequestContext,
  route: RouteMatch,
  options: {
    authenticate: (req: Request) => Promise<object>;
    checkPolicies: (user: object, handlers: PolicyHandler[]) => void;
  },
): Promise<void> {
  if (route.isPublic !== true) {
    ctx.user = await options.authenticate(ctx.req as Request);
  }
  if (route.policyHandlers !== undefined && route.policyHandlers.length > 0) {
    options.checkPolicies((ctx.user ?? {}) as object, route.policyHandlers);
  }
  if (route.bodyDto !== undefined) {
    ctx.body = await validateBody(ctx.body, route.bodyDto);
  }
  await route.handler(ctx);
}
