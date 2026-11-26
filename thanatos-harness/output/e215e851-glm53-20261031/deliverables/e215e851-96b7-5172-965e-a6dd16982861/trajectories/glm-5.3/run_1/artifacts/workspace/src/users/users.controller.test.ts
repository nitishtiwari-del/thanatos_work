import { Reply } from '../http/reply';
import { Router } from '../http/router';
import { UsersService } from './users.service';
import { UsersController } from './users.controller';

const usersService = {
  getByUsername: jest.fn(),
  edit: jest.fn(),
  delete: jest.fn(),
} as unknown as UsersService;

/** Collects the response the controller writes. */
function response() {
  const res = {
    req: { method: 'GET' },
    headers: {},
    statusCode: 200,
    headersSent: false,
    body: '',
    writeHead(status: number, headers: Record<string, unknown>) {
      res.statusCode = status;
      res.headers = headers;
      res.headersSent = true;
    },
    write(chunk: string) {
      res.body += chunk;
      return true;
    },
    end() {
      res.headersSent = true;
    },
  };
  return res;
}

function context(overrides: Record<string, unknown> = {}) {
  const res = response();
  return {
    res,
    ctx: {
      req: { method: 'GET' },
      reply: new Reply(res as never),
      url: '/api/v1/users/alice',
      params: { username: 'alice' },
      query: {},
      body: undefined,
      ...overrides,
    },
  };
}

describe('UsersController', () => {
  it('is defined', () => {
    expect(new UsersController(usersService)).toBeDefined();
  });

  it('registers the user routes', () => {
    const router = new Router();
    new UsersController(usersService).register(router);

    expect(router.find('GET', '/api/v1/users/user').match).not.toBeNull();
    expect(router.find('GET', '/api/v1/users/alice').match).not.toBeNull();
    expect(router.find('PATCH', '/api/v1/users').match).not.toBeNull();
    expect(router.find('DELETE', '/api/v1/users/alice').match).not.toBeNull();
  });

  it('requires authentication for every route', () => {
    const router = new Router();
    new UsersController(usersService).register(router);

    expect(
      router.find('GET', '/api/v1/users/user').match?.isPublic,
    ).toBeFalsy();
    expect(
      router.find('DELETE', '/api/v1/users/alice').match?.isPublic,
    ).toBeFalsy();
  });

  it('attaches the delete policy to the delete route', () => {
    const router = new Router();
    new UsersController(usersService).register(router);

    expect(
      router.find('DELETE', '/api/v1/users/alice').match?.policyHandlers,
    ).toHaveLength(1);
  });

  it('validates the patch payload against the DTO', () => {
    const router = new Router();
    new UsersController(usersService).register(router);

    expect(router.find('PATCH', '/api/v1/users').match?.bodyDto).toBeDefined();
  });

  it('returns the authenticated user on the me route', async () => {
    const router = new Router();
    new UsersController(usersService).register(router);
    const { res, ctx } = context({ user: { id: 1, username: 'alice' } });

    await router.find('GET', '/api/v1/users/user').match?.handler(ctx as never);

    expect(res.statusCode).toBe(200);
    expect(JSON.parse(res.body)).toEqual({ id: 1, username: 'alice' });
  });

  it('throws a bad request when the user cannot be found', async () => {
    (usersService.getByUsername as jest.Mock).mockResolvedValueOnce(null);
    const router = new Router();
    new UsersController(usersService).register(router);
    const { ctx } = context();

    await expect(
      router.find('GET', '/api/v1/users/alice').match?.handler(ctx as never),
    ).rejects.toMatchObject({ status: 400 });
  });
});
