/**
 * Application configuration, replacing `application.yml` / `application-dev.yml`.
 *
 * The property names, their placeholders and their defaults are the ones the Spring
 * configuration used:
 *
 *   security.jwt.token.secret-key            ${JWT_SECRET:secret-key}
 *   security.jwt.token.expire-length         ${JWT_EXPIRE_MS:300000}
 *   security.jwt.refresh-token.expire-length ${JWT_REFRESH_EXPIRE_MS:604800000}
 *   server.port                              8080
 *
 * Every property may also be supplied under its canonical (relaxed-binding) environment
 * variable name, which — like an environment variable in Spring Boot — takes precedence over
 * the value configured in the YAML files.
 */

/** Thrown when a property cannot be bound; aborts start-up, like a Spring `BeanCreationException`. */
export class ConfigurationError extends Error {}

const PROPERTIES = {
  secretKey: {
    name: 'security.jwt.token.secret-key',
    placeholder: 'JWT_SECRET',
    default: 'secret-key',
  },
  tokenExpireLength: {
    name: 'security.jwt.token.expire-length',
    placeholder: 'JWT_EXPIRE_MS',
    default: '300000',
  },
  refreshTokenExpireLength: {
    name: 'security.jwt.refresh-token.expire-length',
    placeholder: 'JWT_REFRESH_EXPIRE_MS',
    default: '604800000',
  },
  serverPort: {
    name: 'server.port',
    placeholder: null,
    default: '8080',
  },
};

/** `security.jwt.token.secret-key` -> `SECURITY_JWT_TOKEN_SECRET_KEY`, as Spring's relaxed binding does. */
function canonicalEnvName(propertyName) {
  return propertyName.toUpperCase().replace(/[.-]/g, '_');
}

/**
 * Resolves a property the way Spring's `Environment` does: the OS environment (canonical name
 * first, then the literal property name) wins over the YAML value, and the YAML value is itself
 * a `${PLACEHOLDER:default}` resolved against the environment. An environment variable that is
 * set but empty is a value, not an absent one.
 */
function resolve(property, env) {
  for (const key of [canonicalEnvName(property.name), property.name]) {
    if (Object.hasOwn(env, key)) {
      return env[key];
    }
  }
  if (property.placeholder !== null && Object.hasOwn(env, property.placeholder)) {
    return env[property.placeholder];
  }
  return property.default;
}

/**
 * Parses a textual property value into an integer the way Spring's `NumberUtils.parseNumber`
 * does: surrounding whitespace is trimmed, `0x`/`0X`/`#` prefixes are read as hexadecimal and
 * everything else must be a plain signed decimal. An empty value cannot be bound to a numeric
 * type at all.
 */
function parseNumber(value, propertyName) {
  const text = value.trim();
  if (text.length === 0) {
    throw new ConfigurationError(
      `Failed to convert value of type 'java.lang.String' to required type 'long'; ` +
        `a null value cannot be assigned to a primitive type (property '${propertyName}')`,
    );
  }
  const hex = /^([+-]?)(?:0[xX]|#)([0-9a-fA-F]+)$/.exec(text);
  const parsed = hex
    ? Number.parseInt(`${hex[1]}${hex[2]}`, 16)
    : /^[+-]?[0-9]+$/.test(text)
      ? Number.parseInt(text, 10)
      : Number.NaN;
  if (!Number.isFinite(parsed)) {
    throw new ConfigurationError(
      `Failed to convert value of type 'java.lang.String' to required type 'long'; ` +
        `For input string: "${text}" (property '${propertyName}')`,
    );
  }
  return parsed;
}

/**
 * Builds the application configuration. Throws {@link ConfigurationError} for a value that
 * cannot be bound, which stops the service from starting.
 */
export function loadProperties(env = process.env) {
  const secretKey = resolve(PROPERTIES.secretKey, env);
  const validityInMilliseconds = parseNumber(
    resolve(PROPERTIES.tokenExpireLength, env),
    PROPERTIES.tokenExpireLength.name,
  );
  const refreshValidityInMilliseconds = parseNumber(
    resolve(PROPERTIES.refreshTokenExpireLength, env),
    PROPERTIES.refreshTokenExpireLength.name,
  );

  // `server.port` binds to an Integer rather than a primitive, so an empty value simply leaves
  // the port unset and the default from the dev profile applies.
  const portValue = resolve(PROPERTIES.serverPort, env);
  const port =
    portValue.trim().length === 0 ? 8080 : parseNumber(portValue, PROPERTIES.serverPort.name);

  return { secretKey, validityInMilliseconds, refreshValidityInMilliseconds, port };
}
