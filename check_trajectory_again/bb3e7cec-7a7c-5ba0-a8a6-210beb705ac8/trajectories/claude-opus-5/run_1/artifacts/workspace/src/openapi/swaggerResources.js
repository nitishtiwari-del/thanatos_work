import { readFileSync, statSync } from 'node:fs';
import { dirname, join, normalize } from 'node:path';
import { fileURLToPath } from 'node:url';

import { openApiDocument } from './apiDocs.js';
import { omap, toJsonText, toYamlText } from './serialize.js';

/**
 * The documentation endpoints: the OpenAPI document in both of its forms, the Swagger UI
 * configuration, the `/swagger-ui.html` redirect and the Swagger UI assets themselves.
 */

const SWAGGER_UI_DIST = dirname(
  fileURLToPath(import.meta.resolve('swagger-ui-dist/package.json')),
);

const API_DOCS_URL = '/v3/api-docs';
const SWAGGER_UI_PATH = '/swagger-ui';
const SWAGGER_CONFIG_URL = `${API_DOCS_URL}/swagger-config`;
const OAUTH2_REDIRECT_URL = `${SWAGGER_UI_PATH}/oauth2-redirect.html`;
/** The URL the stock Swagger UI initializer points at; springdoc strips it. */
const SWAGGER_UI_DEFAULT_URL = 'https://petstore.swagger.io/v2/swagger.json';

const CONTENT_TYPES = new Map([
  ['.html', 'text/html'],
  ['.css', 'text/css'],
  ['.js', 'text/javascript'],
  ['.json', 'application/json'],
  ['.map', 'application/json'],
  ['.png', 'image/png'],
  ['.txt', 'text/plain'],
]);

/** The base URL of the request, which is the server URL springdoc generates. */
function serverUrl(request) {
  const host = request.headers.host ?? 'localhost';
  return `http://${host}`;
}

export function documentationRoutes() {
  return [
    {
      method: 'GET',
      pattern: API_DOCS_URL,
      produces: 'application/json',
      returns: 'string',
      invoke: (ctx) => toJsonText(openApiDocument(serverUrl(ctx.request))),
    },
    {
      method: 'GET',
      pattern: `${API_DOCS_URL}.yaml`,
      produces: 'application/vnd.oai.openapi',
      returns: 'string',
      invoke: (ctx) => toYamlText(openApiDocument(serverUrl(ctx.request))),
    },
    {
      method: 'GET',
      pattern: SWAGGER_CONFIG_URL,
      produces: 'application/json',
      returns: 'json',
      // `SwaggerUiConfigParameters#getConfigParameters` collects its entries in a sorted map.
      invoke: (ctx) =>
        omap([
          ['configUrl', SWAGGER_CONFIG_URL],
          ['oauth2RedirectUrl', `${serverUrl(ctx.request)}${OAUTH2_REDIRECT_URL}`],
          ['url', API_DOCS_URL],
        ]),
    },
    {
      method: 'GET',
      pattern: '/swagger-ui.html',
      returns: 'redirect',
      invoke: () => `${SWAGGER_UI_PATH}/index.html?configUrl=${SWAGGER_CONFIG_URL}`,
    },
  ];
}

/**
 * The resource handler springdoc registers for the Swagger UI assets. Returns the resource, or
 * `null` when there is nothing at that path — in which case the request has no handler at all.
 */
export function resolveSwaggerUiResource(segments) {
  if (segments.length < 2 || segments[0] !== 'swagger-ui') {
    return null;
  }
  const relative = segments.slice(1).join('/');
  if (relative.length === 0 || relative.includes('\0')) {
    return null;
  }
  const resolved = normalize(join(SWAGGER_UI_DIST, relative));
  if (!resolved.startsWith(`${SWAGGER_UI_DIST}/`)) {
    return null;
  }
  let content;
  let lastModified;
  try {
    content = readFileSync(resolved);
    lastModified = statSync(resolved).mtimeMs;
  } catch {
    return null;
  }
  const extension = resolved.slice(resolved.lastIndexOf('.'));
  if (relative === 'swagger-initializer.js') {
    // springdoc's index page transformer drops the default petstore URL so that the
    // configuration from `configUrl` is the one Swagger UI uses.
    content = Buffer.from(
      content.toString('utf8').replace(SWAGGER_UI_DEFAULT_URL, ''),
      'utf8',
    );
  }
  return {
    content,
    lastModified,
    contentType: CONTENT_TYPES.get(extension) ?? 'application/octet-stream',
  };
}
