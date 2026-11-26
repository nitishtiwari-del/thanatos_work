import { toJsonText } from '../openapi/serialize.js';
import { resolveSwaggerUiResource } from '../openapi/swaggerResources.js';
import {
  AccessDeniedError,
  HttpMediaTypeNotAcceptableError,
  HttpMediaTypeNotSupportedError,
  HttpMessageNotReadableError,
  HttpRequestMethodNotSupportedError,
  MissingServletRequestParameterError,
  NoResourceFoundError,
} from '../exception/webExceptions.js';
import { hasAnyRole } from '../security/webSecurityConfig.js';
import { JsonBindError, readJson } from './json.js';
import {
  ALL,
  APPLICATION_JSON,
  APPLICATION_JSON_PLUS,
  formatMediaType,
  InvalidMediaTypeError,
  isReadableJson,
  parseAccept,
  parseMediaType,
  selectMediaType,
  TEXT_PLAIN,
} from './mediaType.js';
import { compilePathPattern, matchPathPattern } from './pathPattern.js';
import { parseForm, parseMultipart, pathOf } from './requestPath.js';

/**
 * The dispatcher: handler mapping, argument resolution and writing the return value.
 *
 * The producible media types of a handler without a `produces` attribute are the ones of every
 * message converter that can write its return type, in converter order — which is why a `String`
 * return value is written as `text/plain;charset=UTF-8` by default but as `application/json`
 * (and still unquoted) when that is what the client asked for.
 */
const STRING_PRODUCIBLE = [TEXT_PLAIN, ALL, APPLICATION_JSON, APPLICATION_JSON_PLUS];
const JSON_PRODUCIBLE = [APPLICATION_JSON, APPLICATION_JSON_PLUS];
const OCTET_STREAM = { type: 'application', subtype: 'octet-stream', quality: 1, parameters: {} };

/**
 * The methods a path accepts are collected into a hash set before the `Allow` header is built,
 * so they come out in that set's iteration order rather than in the order they were declared.
 */
function javaStringHashCode(text) {
  let hash = 0;
  for (let index = 0; index < text.length; index++) {
    hash = (Math.imul(31, hash) + text.charCodeAt(index)) | 0;
  }
  return hash;
}

function hashSetOrder(values) {
  const table = 16;
  const buckets = new Map();
  for (const value of values) {
    const hash = javaStringHashCode(value);
    const index = (hash ^ (hash >>> 16)) & (table - 1);
    const bucket = buckets.get(index);
    if (bucket) {
      bucket.push(value);
    } else {
      buckets.set(index, [value]);
    }
  }
  return [...buckets.keys()].sort((left, right) => left - right).flatMap((key) => buckets.get(key));
}

export class Dispatcher {
  #routes;

  constructor(routes) {
    this.#routes = routes.map((route) => ({ ...route, compiled: compilePathPattern(route.pattern) }));
  }

  async dispatch(request, response, authentication) {
    // A pre-flight request is handed to the CORS processor, and with no CORS configuration
    // registered it is rejected — whatever handler the path would have had.
    if (isPreFlightRequest(request)) {
      response.send(403, { body: 'Invalid CORS request' });
      return;
    }

    const pathMatches = this.#routes
      .map((route) => ({ route, variables: matchPathPattern(route.compiled, request.segments) }))
      .filter((match) => match.variables !== null);

    if (pathMatches.length === 0) {
      this.#handleResource(request, response);
      return;
    }

    const methodMatches = pathMatches.filter(
      ({ route }) =>
        route.method === '*' ||
        route.method === request.method ||
        (request.method === 'HEAD' && route.method === 'GET'),
    );
    if (methodMatches.length === 0) {
      if (request.method === 'OPTIONS') {
        response.send(200, {
          headers: [['Allow', allowHeader(pathMatches.map((match) => match.route.method))]],
        });
        return;
      }
      throw new HttpRequestMethodNotSupportedError(request.method);
    }

    const acceptableTypes = acceptableMediaTypes(request);
    // A literal path pattern is more specific than one with a variable, and a handler that
    // declares the media type it produces is preferred when the client asked for exactly that.
    methodMatches.sort(
      (left, right) =>
        Number(left.route.compiled.hasCapture) - Number(right.route.compiled.hasCapture) ||
        producesRank(left.route, acceptableTypes) - producesRank(right.route, acceptableTypes),
    );
    const { route, variables } = methodMatches[0];

    if (route.produces !== undefined) {
      // The `produces` attribute takes part in the mapping: an `Accept` header it cannot
      // satisfy means no handler matches the request.
      if (selectMediaType(acceptableTypes, [parseMediaType(route.produces)]) === null) {
        throw new HttpMediaTypeNotAcceptableError(`Could not produce ${route.produces}`);
      }
    }

    if (route.preAuthorize !== undefined && !hasAnyRole(authentication, route.preAuthorize)) {
      throw new AccessDeniedError();
    }

    const value = await route.invoke(createInvocationContext(request, variables));
    this.#write(route, response, acceptableTypes, value);
  }

  #write(route, response, acceptableTypes, value) {
    switch (route.returns) {
      case 'none':
        response.send(route.status ?? 200);
        return;
      case 'redirect':
        response.send(307, { headers: [['Location', value]] });
        return;
      case 'json': {
        const selected = selectMediaType(acceptableTypes, JSON_PRODUCIBLE);
        if (selected === null) {
          throw new HttpMediaTypeNotAcceptableError('Could not write the response body');
        }
        response.send(route.status ?? 200, {
          body: toJsonText(value),
          contentType: formatMediaType(selected),
        });
        return;
      }
      case 'string': {
        const producible =
          route.produces !== undefined ? [parseMediaType(route.produces)] : STRING_PRODUCIBLE;
        const selected = selectMediaType(acceptableTypes, producible);
        if (selected === null) {
          throw new HttpMediaTypeNotAcceptableError('Could not write the response body');
        }
        // The string converter leaves a JSON content type without a charset parameter and adds
        // its default charset to everything else.
        const contentType = isReadableJson(selected)
          ? formatMediaType(selected)
          : `${formatMediaType(selected)};charset=UTF-8`;
        response.send(route.status ?? 200, {
          body: value,
          contentType,
          knownContentLength: true,
        });
        return;
      }
      default:
        throw new Error(`Unsupported return handling: ${route.returns}`);
    }
  }

  /** The resource handler mapped at `/**`, which the Swagger UI assets are served from. */
  #handleResource(request, response) {
    const resource = resolveSwaggerUiResource(request.segments);
    if (resource === null) {
      throw new NoResourceFoundError(pathOf(request.segments));
    }
    if (request.method === 'OPTIONS') {
      response.send(200, { headers: [['Allow', 'GET, HEAD, OPTIONS']] });
      return;
    }
    if (request.method !== 'GET' && request.method !== 'HEAD') {
      throw new HttpRequestMethodNotSupportedError(request.method);
    }
    response.send(200, {
      body: resource.content,
      contentType: resource.contentType,
      knownContentLength: true,
      headers: [
        ['Last-Modified', new Date(resource.lastModified).toUTCString()],
        ['Accept-Ranges', 'bytes'],
      ],
    });
  }
}

/**
 * Orders two handlers for the same path and method: one that declares a media type comes first
 * when the client asked for exactly that type, and last otherwise.
 */
function producesRank(route, acceptableTypes) {
  if (route.produces === undefined) {
    return 0;
  }
  const requested = acceptableTypes.some(
    (acceptable) => formatMediaType({ ...acceptable, parameters: {} }) === route.produces,
  );
  return requested ? -1 : 1;
}

function isPreFlightRequest(request) {
  return (
    request.method === 'OPTIONS' &&
    request.headers.origin !== undefined &&
    request.headers['access-control-request-method'] !== undefined
  );
}

function allowHeader(declaredMethods) {
  const allowed = [];
  for (const method of hashSetOrder(new Set(declaredMethods))) {
    allowed.push(method);
    // `HEAD` is implied by `GET` and is listed right after it.
    if (method === 'GET' && !declaredMethods.includes('HEAD')) {
      allowed.push('HEAD');
    }
  }
  allowed.push('OPTIONS');
  return allowed.join(', ');
}

function acceptableMediaTypes(request) {
  try {
    return parseAccept(request.headers.accept);
  } catch (error) {
    if (error instanceof InvalidMediaTypeError) {
      throw new HttpMediaTypeNotAcceptableError(error.message);
    }
    throw error;
  }
}

function createInvocationContext(request, variables) {
  return {
    request,

    pathVariable(name) {
      return variables[name];
    },

    /**
     * `@RequestParam`: query string parameters first, then the ones parsed out of a form-encoded
     * body. Repeated names are bound as a single value, joined with commas, which is how the
     * conversion service turns the parameter array into a `String`.
     */
    requestParam(name) {
      const values = requestParameters(request).get(name);
      if (values === undefined) {
        throw new MissingServletRequestParameterError(name);
      }
      return values.join(',');
    },

    /** `@RequestBody @Valid`. */
    requestBody(read, validate) {
      const json = readRequestBody(request);
      let dto;
      try {
        dto = read(json);
      } catch (error) {
        if (error instanceof JsonBindError) {
          throw new HttpMessageNotReadableError(`JSON parse error: ${error.message}`);
        }
        throw error;
      }
      validate(dto);
      return dto;
    },
  };
}

/**
 * The request parameters: those of the query string, followed by the ones parsed out of the
 * body. Only a `POST` body is parsed, and only when it is form-encoded or multipart.
 */
function requestParameters(request) {
  if (request.parameters === undefined) {
    const parameters = new Map(request.query);
    for (const [name, values] of bodyParameters(request)) {
      const existing = parameters.get(name);
      if (existing) {
        existing.push(...values);
      } else {
        parameters.set(name, [...values]);
      }
    }
    request.parameters = parameters;
  }
  return request.parameters;
}

function bodyParameters(request) {
  const contentType = request.method === 'POST' ? contentTypeOf(request, false) : null;
  if (contentType === null) {
    return new Map();
  }
  if (contentType.type === 'application' && contentType.subtype === 'x-www-form-urlencoded') {
    return parseForm(request.body.toString('utf8'));
  }
  if (contentType.type === 'multipart' && contentType.subtype === 'form-data') {
    return parseMultipart(request.body, contentType.parameters.boundary);
  }
  return new Map();
}

function contentTypeOf(request, strict) {
  const header = request.headers['content-type'];
  if (header === undefined) {
    return null;
  }
  try {
    return parseMediaType(header);
  } catch (error) {
    if (strict) {
      throw new HttpMediaTypeNotSupportedError(error.message);
    }
    return null;
  }
}

function readRequestBody(request) {
  const header = request.headers['content-type'];
  const contentType = header === undefined ? OCTET_STREAM : contentTypeOf(request, true);

  if (!isReadableJson(contentType)) {
    if (header === undefined && request.body.length === 0) {
      throw new HttpMessageNotReadableError('Required request body is missing');
    }
    throw new HttpMediaTypeNotSupportedError(
      `Content-Type '${formatMediaType(contentType)}' is not supported`,
    );
  }
  if (request.body.length === 0) {
    throw new HttpMessageNotReadableError('Required request body is missing');
  }

  let text;
  try {
    text = new TextDecoder(charsetOf(contentType), { fatal: true }).decode(request.body);
  } catch (error) {
    throw new HttpMessageNotReadableError(`JSON parse error: ${error.message}`);
  }

  let json;
  try {
    json = readJson(text);
  } catch (error) {
    if (error instanceof JsonBindError) {
      throw new HttpMessageNotReadableError(`JSON parse error: ${error.message}`);
    }
    throw error;
  }
  if (json.kind === 'null') {
    throw new HttpMessageNotReadableError('Required request body is missing');
  }
  return json;
}

function charsetOf(contentType) {
  const charset = contentType.parameters?.charset;
  if (charset === undefined) {
    return 'utf-8';
  }
  try {
    new TextDecoder(charset);
    return charset;
  } catch {
    throw new HttpMediaTypeNotSupportedError(`Unsupported charset '${charset}'`);
  }
}
