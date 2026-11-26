import { OperationObject, PathItemObject } from '../openapi/types';

/**
 * Methods documented for the catch-all transport route.
 *
 * This is the set of methods the documentation has always advertised; the
 * methods the route actually answers on are listed in `mcp.routes.ts` and the
 * MCP SDK decides per method what it supports.
 */
const DOCUMENTED_TRANSPORT_METHODS = [
  'get',
  'post',
  'put',
  'delete',
  'patch',
  'options',
  'head',
  'search',
] as const;

function transportOperations(): PathItemObject {
  const operations: PathItemObject = {};
  for (const method of DOCUMENTED_TRANSPORT_METHODS) {
    const operation: OperationObject = {
      operationId: `McpController_transport_${method}`,
      parameters: [],
      responses: { '200': { description: '' } },
      tags: ['mcp'],
    };
    operations[method] = operation;
  }
  return operations;
}

/** OpenAPI description of the MCP gateway and transport routes. */
export const mcpPaths: Record<string, PathItemObject> = {
  '/api/v1/mcp/inventory': {
    get: {
      operationId: 'McpController_inventory',
      parameters: [],
      responses: { '200': { description: '' } },
      tags: ['mcp'],
    },
  },
  '/api/v1/mcp/invoke': {
    post: {
      operationId: 'McpController_invoke',
      parameters: [],
      responses: { '201': { description: '' } },
      tags: ['mcp'],
    },
  },
  '/api/v1/mcp/resource': {
    get: {
      operationId: 'McpController_resource',
      parameters: [
        {
          name: 'serverId',
          required: true,
          in: 'query',
          schema: { type: 'string' },
        },
        {
          name: 'uri',
          required: true,
          in: 'query',
          schema: { type: 'string' },
        },
      ],
      responses: { '200': { description: '' } },
      tags: ['mcp'],
    },
  },
  '/api/v1/mcp/chat': {
    post: {
      operationId: 'McpController_chat',
      parameters: [],
      responses: { '201': { description: '' } },
      tags: ['mcp'],
    },
  },
  '/api/v1/mcp/transport': transportOperations(),
};
