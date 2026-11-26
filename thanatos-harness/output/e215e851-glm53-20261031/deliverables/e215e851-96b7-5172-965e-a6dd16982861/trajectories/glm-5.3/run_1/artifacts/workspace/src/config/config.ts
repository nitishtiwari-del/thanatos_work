import { config as parseEnvFile } from 'dotenv';
import * as Joi from 'joi';

/**
 * Loads and validates the environment variables the service reads. The schema,
 * its defaults and the startup crash on a missing required variable (the JWT
 * encryption key) are unchanged.
 */
export interface AppConfig {
  APP_ENV: 'development' | 'production';
  PORT: number;
  WEBTOKEN_ENCRYPTION_KEY: string;
  WEBTOKEN_EXPIRATION_TIME: number;
  DB_TYPE: 'mysql' | 'mariadb' | 'postgres';
  DB_USERNAME: string;
  DB_PASSWORD: string;
  DB_HOST: string;
  DB_PORT: number;
  DB_DATABASE: string;
  MCP_SERVER_NAME: string;
  MCP_SERVER_VERSION: string;
  MCP_CLIENT_REMOTES: string;
}

const validationSchema = Joi.object({
  APP_ENV: Joi.string()
    .valid('development', 'production')
    .default('development'),
  PORT: Joi.number().default(3333),
  WEBTOKEN_ENCRYPTION_KEY: Joi.string().required(),
  WEBTOKEN_EXPIRATION_TIME: Joi.number().default(1800),
  DB_TYPE: Joi.string().valid('mysql', 'mariadb', 'postgres').default('mysql'),
  DB_USERNAME: Joi.string().default('root'),
  DB_PASSWORD: Joi.string().allow('').default(''),
  DB_HOST: Joi.string().default('localhost'),
  DB_PORT: Joi.number().default(3306),
  DB_DATABASE: Joi.string().default('nest'),
  MCP_SERVER_NAME: Joi.string().default('nest-rest-typeorm-mcp'),
  MCP_SERVER_VERSION: Joi.string().default('1.0.0'),
  MCP_CLIENT_REMOTES: Joi.string().allow('').default(''),
});

/** Reads an optional `.env` file, then validates the environment. */
export function loadConfig(): AppConfig {
  parseEnvFile();

  const { error, value } = validationSchema.validate(process.env, {
    abortEarly: false,
    allowUnknown: true,
  });

  if (error) {
    throw new Error(`Config validation error: ${error.message}`);
  }

  return value as AppConfig;
}
