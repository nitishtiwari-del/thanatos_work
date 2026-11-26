import * as dotenv from 'dotenv';
import { existsSync, readFileSync } from 'fs';
import * as joi from 'joi';
import { resolve } from 'path';

export type AppEnv = 'development' | 'production';
export type DbType = 'mysql' | 'mariadb' | 'postgres';

/** Fully resolved and validated application configuration. */
export interface AppConfig {
  APP_ENV: AppEnv;
  PORT: number;
  WEBTOKEN_ENCRYPTION_KEY: string;
  WEBTOKEN_EXPIRATION_TIME: number;
  DB_TYPE: DbType;
  DB_USERNAME: string;
  DB_PASSWORD: string;
  DB_HOST: string;
  DB_PORT: number;
  DB_DATABASE: string;
  MCP_SERVER_NAME: string;
  MCP_SERVER_VERSION: string;
  MCP_CLIENT_REMOTES: string;
}

export const configValidationSchema = joi.object({
  APP_ENV: joi
    .string()
    .valid('development', 'production')
    .default('development'),
  PORT: joi.number().default(3333),
  WEBTOKEN_ENCRYPTION_KEY: joi.string().required(),
  WEBTOKEN_EXPIRATION_TIME: joi.number().default(1800),
  DB_TYPE: joi.string().valid('mysql', 'mariadb', 'postgres').default('mysql'),
  DB_USERNAME: joi.string().default('root'),
  DB_PASSWORD: joi.string().allow('').default(''),
  DB_HOST: joi.string().default('localhost'),
  DB_PORT: joi.number().default(3306),
  DB_DATABASE: joi.string().default('nest'),
  MCP_SERVER_NAME: joi.string().default('nest-rest-typeorm-mcp'),
  MCP_SERVER_VERSION: joi.string().default('1.0.0'),
  MCP_CLIENT_REMOTES: joi.string().allow('').default(''),
});

const CONFIG_KEYS: Array<keyof AppConfig> = [
  'APP_ENV',
  'PORT',
  'WEBTOKEN_ENCRYPTION_KEY',
  'WEBTOKEN_EXPIRATION_TIME',
  'DB_TYPE',
  'DB_USERNAME',
  'DB_PASSWORD',
  'DB_HOST',
  'DB_PORT',
  'DB_DATABASE',
  'MCP_SERVER_NAME',
  'MCP_SERVER_VERSION',
  'MCP_CLIENT_REMOTES',
];

/**
 * Publishes the resolved values back onto `process.env` without overwriting
 * anything the environment already provided, so code (and tooling) that reads
 * `process.env` directly sees the same defaults the application resolved.
 */
function assignToProcessEnv(config: Record<string, unknown>): void {
  for (const [key, value] of Object.entries(config)) {
    if (key in process.env) {
      continue;
    }
    if (
      typeof value === 'string' ||
      typeof value === 'number' ||
      typeof value === 'boolean'
    ) {
      process.env[key] = String(value);
    }
  }
}

/**
 * Loads the configuration from the environment, falling back to a `.env` file
 * in the working directory, and validates it.
 *
 * @throws Error when a required variable is missing or a value is not accepted.
 */
export function loadConfig(
  envFilePath: string = resolve(process.cwd(), '.env'),
): AppConfig {
  const fromFile = existsSync(envFilePath)
    ? dotenv.parse(readFileSync(envFilePath))
    : {};

  const { error, value } = configValidationSchema.validate(
    { ...fromFile, ...process.env },
    { abortEarly: false, allowUnknown: true },
  );

  if (error) {
    throw new Error(`Config validation error: ${error.message}`);
  }

  const validated = value as Record<string, unknown>;
  assignToProcessEnv(validated);

  return Object.freeze(
    Object.fromEntries(
      CONFIG_KEYS.map((key) => [key, validated[key]]),
    ) as unknown as AppConfig,
  );
}
