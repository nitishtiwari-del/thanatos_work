import { appPaths } from '../app.openapi';
import { authPaths, authSchemas } from '../auth/auth.openapi';
import { mcpPaths } from '../mcp/mcp.openapi';
import { usersPaths, usersSchemas } from '../users/users.openapi';
import { OpenApiDocument } from './types';

export const OPEN_API_ROOT = 'api/v1/docs';
export const OPEN_API_NAME = 'API';
export const OPEN_API_DESCRIPTION = 'API Description';
export const OPEN_API_CURRENT_VERSION = '1.0';

/** Assembles the OpenAPI document from the per-feature descriptions. */
export function buildOpenApiDocument(): OpenApiDocument {
  return {
    openapi: '3.0.0',
    paths: {
      ...appPaths,
      ...authPaths,
      ...usersPaths,
      ...mcpPaths,
    },
    info: {
      title: OPEN_API_NAME,
      description: OPEN_API_DESCRIPTION,
      version: OPEN_API_CURRENT_VERSION,
      contact: {},
    },
    tags: [],
    servers: [{ url: '/api' }],
    components: {
      securitySchemes: {
        bearer: {
          scheme: 'bearer',
          bearerFormat: 'JWT',
          type: 'http',
        },
      },
      schemas: {
        ...authSchemas,
        ...usersSchemas,
      },
    },
  };
}
