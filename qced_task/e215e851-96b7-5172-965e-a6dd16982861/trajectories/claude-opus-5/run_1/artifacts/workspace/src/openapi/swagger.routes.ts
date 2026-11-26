import { Router } from 'express';
import * as yaml from 'js-yaml';
import { dirname } from 'path';

import { NotFoundException } from '../http/exceptions';
import { send } from '../http/reply';
import { RoutePipeline, withPipeline } from '../http/route';
import { staticFilesHandler } from '../http/static';
import { OpenApiDocument } from './types';
import { buildSwaggerHtml, buildSwaggerInitJs } from './swagger-ui';

/** Directory the Swagger UI assets are shipped in. */
function swaggerAssetsPath(): string {
  return dirname(require.resolve('swagger-ui-dist/package.json'));
}

/**
 * Serves the documentation surface: the Swagger UI page, its bootstrap script,
 * the raw document as JSON and YAML, and the UI's own static assets.
 *
 * The page is reachable both with and without a trailing slash, and the asset
 * prefix baked into the markup differs between the two so relative asset URLs
 * resolve either way. The assets are therefore mounted twice as well.
 */
export function createSwaggerRouter(
  pipeline: RoutePipeline,
  document: OpenApiDocument,
  path: string,
): Router {
  const router = Router({ caseSensitive: true, strict: true });
  const assetsPath = swaggerAssetsPath();
  const lastSubdirectory = path.split('/').slice(-1).pop() ?? '';

  const html = buildSwaggerHtml(`./${lastSubdirectory}/`);
  const htmlForTrailingSlash = buildSwaggerHtml('./');
  const initJs = buildSwaggerInitJs(document);

  const serveInitJs = withPipeline(pipeline, (_req, res) => {
    send(res, 200, Buffer.from(initJs), 'application/javascript');
  });

  const servePage = withPipeline(pipeline, (req, res) => {
    const body = req.originalUrl.endsWith('/') ? htmlForTrailingSlash : html;
    send(res, 200, Buffer.from(body), 'text/html');
  });

  router.get(`${path}/swagger-ui-init.js`, serveInitJs);
  router.get(`${path}/${lastSubdirectory}/swagger-ui-init.js`, serveInitJs);
  router.get(path, servePage);
  router.get(`${path}/index.html`, servePage);
  router.get(
    `${path}/LICENSE`,
    withPipeline(pipeline, () => {
      throw new NotFoundException();
    }),
  );
  router.get(`${path}/`, servePage);

  router.get(
    `${path}-json`,
    withPipeline(pipeline, (_req, res) => {
      send(
        res,
        200,
        Buffer.from(JSON.stringify(document)),
        'application/json; charset=utf-8',
      );
    }),
  );
  router.get(
    `${path}-yaml`,
    withPipeline(pipeline, (_req, res) => {
      const body = yaml.dump(document, { skipInvalid: true, noRefs: true });
      send(res, 200, Buffer.from(body), 'text/yaml');
    }),
  );

  // The deeper prefix is registered first so it wins over the shallower one.
  router.get(
    `${path}/${lastSubdirectory}/*`,
    withPipeline(pipeline, staticFilesHandler(assetsPath)),
  );
  router.get(
    `${path}/*`,
    withPipeline(pipeline, staticFilesHandler(assetsPath)),
  );

  return router;
}
