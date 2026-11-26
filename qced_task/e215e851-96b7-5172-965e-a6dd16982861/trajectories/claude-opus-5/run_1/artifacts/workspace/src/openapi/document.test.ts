import * as yaml from 'js-yaml';

import { buildOpenApiDocument } from './document';
import { buildSwaggerHtml, buildSwaggerInitJs } from './swagger-ui';

describe('buildOpenApiDocument', () => {
  const document = buildOpenApiDocument();

  it('describes the API behind the global prefix', () => {
    expect(document.openapi).toBe('3.0.0');
    expect(document.servers).toEqual([{ url: '/api' }]);
    expect(document.info).toEqual({
      title: 'API',
      description: 'API Description',
      version: '1.0',
      contact: {},
    });
  });

  it('documents every route of the API', () => {
    expect(Object.keys(document.paths)).toEqual([
      '/api',
      '/api/v1/auth/login',
      '/api/v1/auth/register',
      '/api/v1/users/user',
      '/api/v1/users/{username}',
      '/api/v1/users',
      '/api/v1/mcp/inventory',
      '/api/v1/mcp/invoke',
      '/api/v1/mcp/resource',
      '/api/v1/mcp/chat',
      '/api/v1/mcp/transport',
    ]);
  });

  it('declares bearer authentication for the protected routes', () => {
    expect(document.components.securitySchemes.bearer).toEqual({
      scheme: 'bearer',
      bearerFormat: 'JWT',
      type: 'http',
    });
    expect(document.paths['/api/v1/users/user'].get?.security).toEqual([
      { bearer: [] },
    ]);
    expect(document.paths['/api/v1/auth/login'].post?.security).toBeUndefined();
  });

  it('exposes the payload schemas referenced by the request bodies', () => {
    expect(Object.keys(document.components.schemas)).toEqual([
      'LoginDto',
      'RegisterDto',
      'PatchUserDto',
    ]);
    expect(
      document.paths['/api/v1/auth/register'].post?.requestBody?.content[
        'application/json'
      ].schema.$ref,
    ).toBe('#/components/schemas/RegisterDto');
  });

  it('serialises to YAML', () => {
    const dumped = yaml.dump(document, { skipInvalid: true, noRefs: true });

    expect(dumped.startsWith('openapi: 3.0.0\n')).toBe(true);
    expect(yaml.load(dumped)).toEqual(JSON.parse(JSON.stringify(document)));
  });
});

describe('swagger ui', () => {
  it('renders asset urls relative to the requested path', () => {
    expect(buildSwaggerHtml('./docs/')).toContain(
      '<script src="./docs/swagger-ui-bundle.js"> </script>',
    );
    expect(buildSwaggerHtml('./')).toContain(
      '<script src="./swagger-ui-bundle.js"> </script>',
    );
  });

  it('embeds the document in the bootstrap script', () => {
    const js = buildSwaggerInitJs(buildOpenApiDocument());

    expect(js).toContain('"swaggerDoc": {');
    expect(js).toContain('"customOptions": {}');
    expect(js).toContain('AppController_getStartingMessage');
  });
});
