// Resolve the library's extensionless relative imports (./lib/isEmail) the way its build tool does.
import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

export async function resolve(specifier, context, next) {
  if (specifier.startsWith('.') && !/\.(js|mjs|cjs|json)$/.test(specifier)) {
    const path = fileURLToPath(new URL(specifier, context.parentURL));
    if (existsSync(`${path}.js`)) return next(`${specifier}.js`, context);
    if (existsSync(`${path}/index.js`)) return next(`${specifier}/index.js`, context);
  }
  return next(specifier, context);
}
