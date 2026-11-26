import * as jwt from 'jsonwebtoken';

import { UnauthorizedException } from '../http/exceptions';
import { buildUser, createFakeRepositories } from '../testing/repositories';
import { UsersService } from '../users/users.service';
import { AuthService } from './auth.service';

const SECRET = 'test-secret';

function createService(seed = [buildUser()]): AuthService {
  const repositories = createFakeRepositories(seed);
  return new AuthService(
    { secret: SECRET, expiresIn: 2400 },
    new UsersService(repositories.users, repositories.userRoles),
  );
}

describe('AuthService', () => {
  it('issues a token carrying the user identity', async () => {
    const user = buildUser();

    const result = await createService().createToken(user);

    expect(result.expiration).toBe(2400);
    expect(result.expirationFormatted).toEqual(expect.any(String));

    const claims = jwt.verify(result.token, SECRET) as Record<string, unknown>;
    expect(claims).toMatchObject({
      id: user.id,
      username: user.username,
      name: user.name,
      email: user.email,
    });
    expect((claims.exp as number) - (claims.iat as number)).toBe(2400);
  });

  it('rejects a token signed with a different secret', async () => {
    const result = await createService().createToken(buildUser());

    expect(() => jwt.verify(result.token, 'other-secret')).toThrow();
  });

  it('refuses credentials that do not match a user', async () => {
    await expect(
      createService([]).validateUser({
        username: 'alice',
        password: 'password1',
      }),
    ).rejects.toBeInstanceOf(UnauthorizedException);
  });
});
