import type { IncomingMessage } from 'http';

import type { ClassConstructor } from 'class-transformer';
import { parse as parseQuerystring } from 'fast-querystring';

import { Reply } from './reply';
import { safeDecodeUri, safeDecodeUriComponent } from './url';
import type { PolicyHandler } from '../casl/policy-handlers';

export type { PolicyHandler };

export type HttpMethod =
  | 'DELETE'
  | 'GET'
  | 'HEAD'
  | 'PATCH'
  | 'POST'
  | 'PUT'
  | 'OPTIONS';

/** A class whose instance is validated before a handler runs. */
export type DtoConstructor = ClassConstructor<object>;

/**
 * Longest path parameter the router matches, the same ceiling as before: a
 * longer value leaves the request unrouted, which answers with 404.
 */
const MAX_PARAM_LENGTH = 100;

/** Everything a route handler needs about the request it is serving. */
export interface RequestContext {
  readonly req: IncomingMessage;
  readonly reply: Reply;
  /** The request URL as the client sent it, query string included. */
  readonly url: string;
  readonly params: Record<string, string>;
  readonly query: Record<string, string | string[]>;
  /** The parsed request body, when the route method carries one. */
  body: unknown;
  /** The authenticated user, set once the JWT guard has run. */
  user?: object;
}

export type RouteHandler = (ctx: RequestContext) => void | Promise<void>;

interface RouteHandlerMeta {
  /** Skips the JWT guard when the route is marked public. */
  isPublic?: boolean;
  /** Validates the request body against this class before the handler runs. */
  bodyDto?: DtoConstructor;
  /** Runs the CASL policy guard with these handlers before the handler. */
  policyHandlers?: PolicyHandler[];
  /** The handler writes the response itself; framework headers are skipped. */
  rawResponse?: boolean;
}

export interface RouteOptions extends RouteHandlerMeta {
  path: string;
  /** A single HTTP method, or `*` to match every method. */
  method: HttpMethod | '*';
  handler: RouteHandler;
}

/** The outcome of a route lookup: a match, or why there is none. */
export interface RouteLookup {
  match: RouteMatch | null;
  /** Set when the request URL contains a malformed percent escape. */
  badUrl?: string;
}

export interface RouteMatch extends RouteHandlerMeta {
  handler: RouteHandler;
  params: Record<string, string>;
  query: Record<string, string | string[]>;
}

interface Segment {
  kind: 'static' | 'param' | 'wildcard';
  value: string;
}

interface CompiledRoute {
  options: RouteOptions;
  segments: Segment[];
  /** Static segments rank higher, so specific routes win over parameters. */
  specificity: number;
}

/**
 * Route table implementing the matching rules the service has always exposed:
 * paths are compared after decoding non-reserved percent-escapes, static
 * segments win over parameters, matching is case sensitive, and a trailing
 * slash never matches a route registered without one.
 */
export class Router {
  private readonly routes: CompiledRoute[] = [];

  on(options: RouteOptions): void {
    const segments = compile(options.path);
    this.routes.push({ options, segments, specificity: specificity(segments) });
  }

  /**
   * Returns the best matching route together with its captured parameters and
   * parsed query, or null when nothing matches — the caller then answers with
   * the 404 envelope.
   */
  find(method: string, rawUrl: string): RouteLookup {
    try {
      safeDecodeUri(rawUrl);
    } catch {
      // A malformed percent escape leaves the request unrouted, and the
      // caller answers it before any framework header is set.
      return { match: null, badUrl: rawUrl };
    }

    const match = this.lookup(method, rawUrl);
    if (match !== null || method !== 'HEAD') {
      return { match };
    }
    // GET routes also answer HEAD requests, as the router did before.
    return { match: this.lookup('GET', rawUrl) };
  }

  private lookup(method: string, rawUrl: string): RouteMatch | null {
    const { path, querystring, shouldDecodeParam } = safeDecodeUri(rawUrl);
    const query =
      querystring.length === 0
        ? ({} as Record<string, string | string[]>)
        : parseQuerystring(querystring);

    let best: CompiledRoute | null = null;
    let bestScore = -1;
    let bestParams: Record<string, string> = {};

    for (const route of this.routes) {
      if (route.options.method !== '*' && route.options.method !== method) {
        continue;
      }
      const params = match(route.segments, path, shouldDecodeParam);
      if (params === null) {
        continue;
      }
      if (route.specificity > bestScore) {
        best = route;
        bestScore = route.specificity;
        bestParams = params;
      }
    }

    if (best === null) {
      return null;
    }

    return {
      handler: best.options.handler,
      params: bestParams,
      query,
      isPublic: best.options.isPublic,
      bodyDto: best.options.bodyDto,
      policyHandlers: best.options.policyHandlers,
      rawResponse: best.options.rawResponse,
    };
  }
}

function compile(path: string): Segment[] {
  return path.split('/').map((value) => {
    if (value.startsWith('*')) {
      return { kind: 'wildcard', value: value.slice(1) || '*' };
    }
    if (value.startsWith(':')) {
      return { kind: 'param', value: value.slice(1) };
    }
    return { kind: 'static', value };
  });
}

function specificity(segments: Segment[]): number {
  return segments.reduce(
    (score, segment) =>
      score +
      (segment.kind === 'static' ? 2 : segment.kind === 'param' ? 1 : 0),
    0,
  );
}

function match(
  segments: Segment[],
  path: string,
  shouldDecodeParam: boolean,
): Record<string, string> | null {
  const parts = path.split('/');
  const params: Record<string, string> = {};

  for (let i = 0; i < segments.length; i++) {
    const segment = segments[i];

    if (segment.kind === 'wildcard') {
      // Wildcards must be last and capture the rest of the path verbatim.
      if (i !== segments.length - 1) {
        return null;
      }
      const offset = parts.slice(0, i).join('/').length + 1;
      params[segment.value] = decodePart(path.slice(offset), shouldDecodeParam);
      return params;
    }

    const part = parts[i];
    if (part === undefined) {
      return null;
    }
    if (segment.kind === 'static') {
      if (part !== segment.value) {
        return null;
      }
    } else {
      if (part.length > MAX_PARAM_LENGTH) {
        return null;
      }
      // A parameter may be empty: /api/v1/users/ matches :username with ''.
      params[segment.value] = decodePart(part, shouldDecodeParam);
    }
  }

  return parts.length === segments.length ? params : null;
}

function decodePart(value: string, shouldDecodeParam: boolean): string {
  return shouldDecodeParam ? safeDecodeUriComponent(value) : value;
}
