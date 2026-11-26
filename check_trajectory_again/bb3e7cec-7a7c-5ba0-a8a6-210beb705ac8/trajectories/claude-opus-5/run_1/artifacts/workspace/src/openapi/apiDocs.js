import { apiInfo, securitySchemes } from './openApiConfig.js';
import { omap } from './serialize.js';

/**
 * The generated OpenAPI document.
 *
 * It describes the same operations, in the same order, with the same schemas and responses the
 * annotations on `UserController` and the DTOs produced: paths are emitted in reverse order of
 * their mappings, the declared `@ApiResponses` come before the one derived from the return type
 * and are given that return type's content, every operation picks up the `default` response
 * contributed by the controller advice, and the bean validation constraints show up as schema
 * facets.
 */

const ref = (name) => ({ $ref: `#/components/schemas/${name}` });
const jsonContent = (schema) => ({ 'application/json': { schema } });
// No `produces` is declared anywhere, so responses are documented for the default media type.
const anyContent = (schema) => ({ '*/*': { schema } });

const authResponse = () => anyContent(ref('AuthResponseDTO'));
const userResponse = () => anyContent(ref('UserResponseDTO'));
const stringResponse = () => anyContent({ type: 'string' });

/** The response the `@ExceptionHandler` methods of the controller advice contribute. */
const DEFAULT_RESPONSE = ['default', { description: 'default response' }];

const responses = (...entries) => omap(entries);

const usernameParameter = (location) => ({
  name: 'username',
  in: location,
  description: 'Username',
  required: true,
  schema: { type: 'string' },
});

function paths() {
  return {
    '/users/signup': {
      post: {
        tags: ['users'],
        summary: 'Creates user and returns an access/refresh token pair',
        operationId: 'signup',
        requestBody: {
          description: 'Signup User',
          content: jsonContent(ref('UserDataDTO')),
          required: true,
        },
        responses: responses(
          ['400', { description: 'Something went wrong', content: authResponse() }],
          ['403', { description: 'Access denied', content: authResponse() }],
          ['422', { description: 'Username is already in use', content: authResponse() }],
          ['200', { description: 'OK', content: authResponse() }],
          DEFAULT_RESPONSE,
        ),
      },
    },
    '/users/signin': {
      post: {
        tags: ['users'],
        summary: 'Authenticates user and returns an access/refresh token pair',
        operationId: 'login',
        parameters: [
          {
            name: 'username',
            in: 'query',
            description: 'Username',
            required: true,
            schema: { type: 'string' },
          },
          {
            name: 'password',
            in: 'query',
            description: 'Password',
            required: true,
            schema: { type: 'string' },
          },
        ],
        responses: responses(
          ['400', { description: 'Something went wrong', content: authResponse() }],
          ['422', { description: 'Invalid username/password supplied', content: authResponse() }],
          ['200', { description: 'OK', content: authResponse() }],
          DEFAULT_RESPONSE,
        ),
      },
    },
    '/users/refresh': {
      post: {
        tags: ['users'],
        summary: 'Exchanges a refresh token for a new access/refresh token pair',
        description:
          'Does not require an access token, so it works after the access token has expired. ' +
          'The presented refresh token is consumed and replaced by the one in the response.',
        operationId: 'refresh',
        requestBody: { content: jsonContent(ref('RefreshRequestDTO')), required: true },
        responses: responses(
          ['200', { description: 'New token pair issued', content: authResponse() }],
          ['400', { description: 'Something went wrong', content: authResponse() }],
          ['401', { description: 'Expired or invalid refresh token', content: authResponse() }],
          ['404', { description: 'User no longer exists', content: authResponse() }],
          DEFAULT_RESPONSE,
        ),
      },
    },
    '/users/logout': {
      post: {
        tags: ['users'],
        summary: 'Revokes a refresh token',
        description:
          'Idempotent: unknown or already-revoked tokens also return 204. The matching access ' +
          'token stays valid until it expires.',
        operationId: 'logout',
        requestBody: { content: jsonContent(ref('RefreshRequestDTO')), required: true },
        responses: responses(
          ['204', { description: 'Refresh token revoked' }],
          ['400', { description: 'Something went wrong' }],
          DEFAULT_RESPONSE,
        ),
      },
    },
    '/users/{username}': {
      get: {
        tags: ['users'],
        summary: 'Returns user by username',
        operationId: 'search',
        parameters: [usernameParameter('path')],
        responses: responses(
          ['400', { description: 'Something went wrong', content: userResponse() }],
          ['403', { description: 'Access denied', content: userResponse() }],
          ['404', { description: "The user doesn't exist", content: userResponse() }],
          ['401', { description: 'Expired or invalid JWT token', content: userResponse() }],
          ['200', { description: 'OK', content: userResponse() }],
          DEFAULT_RESPONSE,
        ),
        security: [{ bearerAuth: [] }],
      },
      delete: {
        tags: ['users'],
        summary: 'Deletes user by username',
        operationId: 'delete',
        parameters: [usernameParameter('path')],
        responses: responses(
          ['400', { description: 'Something went wrong', content: stringResponse() }],
          ['403', { description: 'Access denied', content: stringResponse() }],
          ['404', { description: "The user doesn't exist", content: stringResponse() }],
          ['401', { description: 'Expired or invalid JWT token', content: stringResponse() }],
          ['200', { description: 'OK', content: stringResponse() }],
          DEFAULT_RESPONSE,
        ),
        security: [{ bearerAuth: [] }],
      },
    },
    '/users/me': {
      get: {
        tags: ['users'],
        summary: "Returns the authenticated user's data",
        operationId: 'whoami',
        responses: responses(
          ['400', { description: 'Something went wrong', content: userResponse() }],
          ['403', { description: 'Access denied', content: userResponse() }],
          ['401', { description: 'Expired or invalid JWT token', content: userResponse() }],
          ['200', { description: 'OK', content: userResponse() }],
          DEFAULT_RESPONSE,
        ),
        security: [{ bearerAuth: [] }],
      },
    },
  };
}

const APP_USER_ROLES_SCHEMA = {
  type: 'array',
  items: { type: 'string', enum: ['ROLE_ADMIN', 'ROLE_CLIENT'] },
};

function schemas() {
  return {
    AuthResponseDTO: {
      type: 'object',
      properties: {
        accessToken: {
          type: 'string',
          description: "Short-lived JWT to send as 'Authorization: Bearer <token>'",
        },
        refreshToken: {
          type: 'string',
          description: 'Long-lived opaque token used to obtain a new access token',
        },
        tokenType: {
          type: 'string',
          description: 'Authentication scheme the access token is used with',
          example: 'Bearer',
        },
        expiresIn: {
          type: 'integer',
          description: 'Access token lifetime in seconds',
          format: 'int64',
        },
      },
    },
    RefreshRequestDTO: {
      required: ['refreshToken'],
      type: 'object',
      properties: {
        refreshToken: {
          type: 'string',
          description: 'The refresh token issued alongside the current access token',
          minLength: 1,
        },
      },
    },
    UserDataDTO: {
      required: ['email', 'password', 'username'],
      type: 'object',
      properties: {
        username: { type: 'string', maxLength: 255, minLength: 4 },
        email: { type: 'string', minLength: 1 },
        password: { type: 'string', minLength: 8 },
        appUserRoles: APP_USER_ROLES_SCHEMA,
      },
    },
    UserResponseDTO: {
      type: 'object',
      properties: {
        id: { type: 'integer', format: 'int32' },
        username: { type: 'string' },
        email: { type: 'string' },
        appUserRoles: APP_USER_ROLES_SCHEMA,
      },
    },
  };
}

/**
 * Builds the document for a request. The server URL is derived from the request, which is what
 * springdoc advertises as the "Generated server url".
 */
export function openApiDocument(serverUrl) {
  return {
    openapi: '3.0.1',
    info: apiInfo(),
    servers: [{ url: serverUrl, description: 'Generated server url' }],
    paths: paths(),
    components: { schemas: schemas(), securitySchemes: securitySchemes() },
  };
}
