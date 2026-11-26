import { mkdtempSync, writeFileSync } from 'fs';
import { tmpdir } from 'os';
import { join } from 'path';

import { loadConfig } from './config.service';

const REQUIRED = { WEBTOKEN_ENCRYPTION_KEY: 'secret' };

describe('loadConfig', () => {
  let saved: NodeJS.ProcessEnv;

  beforeEach(() => {
    saved = process.env;
    process.env = {};
  });

  afterEach(() => {
    process.env = saved;
  });

  function envFile(contents: string): string {
    const path = join(mkdtempSync(join(tmpdir(), 'config-')), '.env');
    writeFileSync(path, contents);
    return path;
  }

  it('applies the documented defaults', () => {
    Object.assign(process.env, REQUIRED);

    expect(loadConfig('/nonexistent/.env')).toEqual({
      APP_ENV: 'development',
      PORT: 3333,
      WEBTOKEN_ENCRYPTION_KEY: 'secret',
      WEBTOKEN_EXPIRATION_TIME: 1800,
      DB_TYPE: 'mysql',
      DB_USERNAME: 'root',
      DB_PASSWORD: '',
      DB_HOST: 'localhost',
      DB_PORT: 3306,
      DB_DATABASE: 'nest',
      MCP_SERVER_NAME: 'nest-rest-typeorm-mcp',
      MCP_SERVER_VERSION: '1.0.0',
      MCP_CLIENT_REMOTES: '',
    });
  });

  it('publishes resolved defaults on process.env', () => {
    Object.assign(process.env, REQUIRED);

    loadConfig('/nonexistent/.env');

    expect(process.env.PORT).toBe('3333');
    expect(process.env.DB_DATABASE).toBe('nest');
  });

  it('coerces numeric values', () => {
    Object.assign(process.env, REQUIRED, { PORT: '4000', DB_PORT: '3307' });

    const config = loadConfig('/nonexistent/.env');

    expect(config.PORT).toBe(4000);
    expect(config.DB_PORT).toBe(3307);
  });

  it('reads an env file but lets the environment win', () => {
    const path = envFile(
      'WEBTOKEN_ENCRYPTION_KEY=from-file\nDB_DATABASE=from-file\n',
    );
    process.env.DB_DATABASE = 'from-environment';

    const config = loadConfig(path);

    expect(config.WEBTOKEN_ENCRYPTION_KEY).toBe('from-file');
    expect(config.DB_DATABASE).toBe('from-environment');
  });

  it('rejects a configuration without an encryption key', () => {
    expect(() => loadConfig('/nonexistent/.env')).toThrow(
      'Config validation error: "WEBTOKEN_ENCRYPTION_KEY" is required',
    );
  });

  it('reports every invalid value at once', () => {
    Object.assign(process.env, REQUIRED, {
      APP_ENV: 'staging',
      DB_PORT: 'abc',
    });

    expect(() => loadConfig('/nonexistent/.env')).toThrow(
      'Config validation error: "APP_ENV" must be one of [development, production]. "DB_PORT" must be a number',
    );
  });

  it('ignores unknown environment variables', () => {
    Object.assign(process.env, REQUIRED, { SOMETHING_ELSE: 'ignored' });

    expect(loadConfig('/nonexistent/.env')).not.toHaveProperty(
      'SOMETHING_ELSE',
    );
  });
});
