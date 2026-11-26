import * as crypto from 'crypto';
import * as jsonwebtoken from 'jsonwebtoken';

import { AppConfig } from '../config/config';
import { UsersService } from '../users/users.service';
import { AuthService } from './auth.service';
import { LoginDto } from './dto/login.dto';
import { User } from '../users/user.entity';

const config = {
  APP_ENV: 'development',
  PORT: 3333,
  WEBTOKEN_ENCRYPTION_KEY: 'uAsBw6WxqD',
  WEBTOKEN_EXPIRATION_TIME: 2400,
  DB_TYPE: 'mysql',
  DB_USERNAME: 'root',
  DB_PASSWORD: '',
  DB_HOST: 'localhost',
  DB_PORT: 3306,
  DB_DATABASE: 'nest',
  MCP_SERVER_NAME: 'nest-rest-typeorm-mcp',
  MCP_SERVER_VERSION: '1.0.0',
  MCP_CLIENT_REMOTES: '',
} as AppConfig;

function user(overrides: Partial<User> = {}): User {
  return {
    id: 1,
    username: 'alice',
    name: 'Alice Smith',
    email: 'alice@example.com',
    gravatar: 'http://www.gravatar.com/avatar/x?s=200&r=pg&d=404',
    roles: [{ id: 1, role: 'SUDO' } as never],
    ...overrides,
  } as User;
}

/** A users service whose lookups are driven by the test. */
function service(lookup: (username: string, password: string) => User | null) {
  return {
    getByUsernameAndPass: (username: string, password: string) =>
      Promise.resolve(lookup(username, password)),
    get: (id: number) => Promise.resolve(id === 1 ? user() : null),
  } as unknown as UsersService;
}

describe('AuthService', () => {
  it('creates a token for a user', async () => {
    const auth = new AuthService(
      service(() => null),
      config,
    );
    const response = await auth.createToken(user());

    expect(response.expiration).toBe(2400);
    expect(response.expirationFormatted).toMatch(/\d{4}/);
    const parts = response.token.split('.');
    expect(parts).toHaveLength(3);
    expect(
      JSON.parse(Buffer.from(parts[0], 'base64').toString('utf8')),
    ).toEqual({
      alg: 'HS256',
      typ: 'JWT',
    });
  });

  it('embeds the user in the token payload', async () => {
    const auth = new AuthService(
      service(() => null),
      config,
    );
    const { token } = await auth.createToken(user());
    const payload = JSON.parse(
      Buffer.from(token.split('.')[1], 'base64').toString('utf8'),
    );

    expect(payload.id).toBe(1);
    expect(payload.username).toBe('alice');
    expect(payload.name).toBe('Alice Smith');
    expect(payload.email).toBe('alice@example.com');
    expect(payload.roles).toEqual([{ id: 1, role: 'SUDO' }]);
    expect(payload.exp).toBeGreaterThan(payload.iat);
  });

  it('returns the user for valid credentials', async () => {
    const expected = user();
    const auth = new AuthService(
      service((username, password) => {
        const digest = crypto.createHmac('sha256', password).digest('hex');
        return username === 'alice' && digest ? expected : null;
      }),
      config,
    );

    await expect(
      auth.validateUser({
        username: 'alice',
        password: 'password123',
      } as LoginDto),
    ).resolves.toBe(expected);
  });

  it('refuses to authenticate an unknown user', async () => {
    const auth = new AuthService(
      service(() => null),
      config,
    );

    await expect(
      auth.validateUser({
        username: 'ghost',
        password: 'password123',
      } as LoginDto),
    ).rejects.toMatchObject({
      getResponse: expect.any(Function),
    });
    const error = await auth
      .validateUser({ username: 'ghost', password: 'password123' } as LoginDto)
      .catch((e: Error) => e);
    expect((error as unknown as { getStatus: () => number }).getStatus()).toBe(
      401,
    );
  });

  it('verifies a token it created and returns its user', async () => {
    const auth = new AuthService(
      service(() => null),
      config,
    );
    const { token } = await auth.createToken(user());

    await expect(auth.verify(token)).resolves.toMatchObject({
      id: 1,
      username: 'alice',
    });
  });

  it('rejects a token signed with another secret', async () => {
    const auth = new AuthService(
      service(() => null),
      config,
    );
    const token = jsonwebtoken.sign({ id: 1 }, 'other-secret');

    await expect(auth.verify(token)).rejects.toMatchObject({ status: 401 });
  });

  it('rejects a malformed token', async () => {
    const auth = new AuthService(
      service(() => null),
      config,
    );
    await expect(auth.verify('not-a-token')).rejects.toMatchObject({
      status: 401,
    });
    await expect(auth.verify('')).rejects.toMatchObject({ status: 401 });
  });

  it('rejects a token whose user no longer exists', async () => {
    const auth = new AuthService(
      {
        getByUsernameAndPass: () => Promise.resolve(null),
        get: () => Promise.resolve(null),
      } as unknown as UsersService,
      config,
    );
    const token = jsonwebtoken.sign({ id: 42 }, config.WEBTOKEN_ENCRYPTION_KEY);

    await expect(auth.verify(token)).rejects.toMatchObject({ status: 401 });
  });
});
