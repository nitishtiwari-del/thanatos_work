import { PathItemObject } from './openapi/types';

/** OpenAPI description of the root route. */
export const appPaths: Record<string, PathItemObject> = {
  '/api': {
    get: {
      operationId: 'AppController_getStartingMessage',
      parameters: [],
      responses: {
        '200': { description: 'Root Request Completed' },
        '400': { description: 'Root Request Failed' },
      },
      security: [{ bearer: [] }],
      tags: ['App'],
    },
  },
};
