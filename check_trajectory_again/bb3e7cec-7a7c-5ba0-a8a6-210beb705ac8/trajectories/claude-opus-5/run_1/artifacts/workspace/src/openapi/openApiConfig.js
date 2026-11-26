/**
 * `OpenApiConfig`: the hand-written part of the OpenAPI document — the `info` block and the
 * `bearerAuth` security scheme. Keys appear in the order the OpenAPI model serializes them.
 */
export function apiInfo() {
  return {
    title: 'JSON Web Token Authentication API',
    description:
      'Sample JWT authentication service. Demo users: `admin` / `admin123456` and `client` / `client123456`. ' +
      'After sign-in, use **Authorize** and enter `Bearer <token>`.',
    contact: { email: 'mauriurraco@gmail.com' },
    license: { name: 'MIT License', url: 'http://opensource.org/licenses/MIT' },
    version: '1.0.0',
  };
}

export function securitySchemes() {
  return {
    bearerAuth: { type: 'http', scheme: 'bearer', bearerFormat: 'JWT' },
  };
}
