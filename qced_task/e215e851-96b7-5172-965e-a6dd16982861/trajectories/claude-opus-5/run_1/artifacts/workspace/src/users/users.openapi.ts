import {
  ParameterObject,
  PathItemObject,
  SchemaObject,
} from '../openapi/types';

const usernamePathParameter: ParameterObject = {
  name: 'username',
  required: true,
  in: 'path',
  schema: { type: 'string' },
};

/** OpenAPI description of the user routes. */
export const usersPaths: Record<string, PathItemObject> = {
  '/api/v1/users/user': {
    get: {
      operationId: 'UsersController_getUser',
      parameters: [],
      responses: {
        '200': { description: '' },
      },
      security: [{ bearer: [] }],
      tags: ['users'],
    },
  },
  '/api/v1/users/{username}': {
    get: {
      operationId: 'UsersController_getUserByUsername',
      parameters: [usernamePathParameter],
      responses: {
        '200': { description: 'Fetch User Request Received' },
        '400': { description: 'Fetch User Request Failed' },
      },
      security: [{ bearer: [] }],
      tags: ['users'],
    },
    delete: {
      operationId: 'UsersController_deleteUserByUsername',
      parameters: [usernamePathParameter],
      responses: {
        '200': { description: 'Delete User Request Received' },
        '400': { description: 'Delete User Request Failed' },
      },
      security: [{ bearer: [] }],
      tags: ['users'],
    },
  },
  '/api/v1/users': {
    patch: {
      operationId: 'UsersController_patchUser',
      parameters: [],
      requestBody: {
        required: true,
        content: {
          'application/json': {
            schema: { $ref: '#/components/schemas/PatchUserDto' },
          },
        },
      },
      responses: {
        '200': { description: 'Patch User Request Received' },
        '400': { description: 'Patch User Request Failed' },
      },
      security: [{ bearer: [] }],
      tags: ['users'],
    },
  },
};

export const usersSchemas: Record<string, SchemaObject> = {
  PatchUserDto: {
    type: 'object',
    properties: {
      email: { type: 'string' },
      username: { type: 'string' },
      name: { type: 'string' },
      password: { type: 'string' },
    },
    required: ['email', 'username', 'name', 'password'],
  },
};
