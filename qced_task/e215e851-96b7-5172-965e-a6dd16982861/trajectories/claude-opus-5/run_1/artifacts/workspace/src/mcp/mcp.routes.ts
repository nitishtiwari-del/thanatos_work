import { Router } from 'express';

import { json, raw, RoutePipeline, withPipeline } from '../http/route';
import { McpController } from './mcp.controller';

const TRANSPORT_PATH = '/api/v1/mcp/transport';

/**
 * MCP gateway routes.
 *
 * The JSON endpoints let any frontend drive MCP without bundling the SDK; the
 * transport endpoint speaks the protocol itself and is registered for every
 * routable method so the SDK can answer with its own `405` and `Allow` header
 * for the ones it does not implement.
 */
export function createMcpRouter(
  pipeline: RoutePipeline,
  controller: McpController,
): Router {
  const router = Router({ caseSensitive: true, strict: true });

  router.get(
    '/api/v1/mcp/inventory',
    withPipeline(
      pipeline,
      json(200, () => controller.inventory()),
    ),
  );

  router.post(
    '/api/v1/mcp/invoke',
    withPipeline(
      pipeline,
      json(201, (req) => controller.invoke(req.body)),
    ),
  );

  router.get(
    '/api/v1/mcp/resource',
    withPipeline(
      pipeline,
      json(200, (req) =>
        // Repeated query parameters arrive as arrays; they are passed through
        // untouched so the gateway reports the value it was actually given.
        controller.resource(
          req.query.serverId as string,
          req.query.uri as string,
        ),
      ),
    ),
  );

  router.post(
    '/api/v1/mcp/chat',
    withPipeline(
      pipeline,
      json(201, (req) => controller.chat(req.body)),
    ),
  );

  const transport = withPipeline(
    pipeline,
    raw((req, res) => controller.transport(req, res)),
  );
  router
    .route(TRANSPORT_PATH)
    .get(transport)
    .head(transport)
    .trace(transport)
    .delete(transport)
    .options(transport)
    .patch(transport)
    .put(transport)
    .post(transport);

  return router;
}
