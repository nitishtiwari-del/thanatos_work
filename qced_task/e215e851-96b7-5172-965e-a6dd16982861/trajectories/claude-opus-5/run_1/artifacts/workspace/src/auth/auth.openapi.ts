import { PathItemObject, SchemaObject } from '../openapi/types';

/** OpenAPI description of the authentication routes. */
export const authPaths: Record<string, PathItemObject> = {
  '/api/v1/auth/login': {
    post: {
      operationId: 'AuthController_login',
      parameters: [],
      requestBody: {
        required: true,
        content: {
          'application/json': {
            schema: { $ref: '#/components/schemas/LoginDto' },
          },
        },
      },
      responses: {
        '201': { description: 'Login Completed' },
        '400': { description: 'Bad Request' },
        '401': { description: 'Unauthorized' },
      },
      tags: ['authentication'],
    },
  },
  '/api/v1/auth/register': {
    post: {
      operationId: 'AuthController_register',
      parameters: [],
      requestBody: {
        required: true,
        content: {
          'application/json': {
            schema: { $ref: '#/components/schemas/RegisterDto' },
          },
        },
      },
      responses: {
        '201': { description: 'Registration Completed' },
        '400': { description: 'Bad Request' },
        '401': { description: 'Unauthorized' },
      },
      tags: ['authentication'],
    },
  },
};

export const authSchemas: Record<string, SchemaObject> = {
  LoginDto: {
    type: 'object',
    properties: {
      username: { type: 'string' },
      password: { type: 'string' },
    },
    required: ['username', 'password'],
  },
  RegisterDto: {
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
