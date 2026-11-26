import { UsersService } from './users.service';
import { User } from './user.entity';
import { UserRoles } from './user-role.entity';
import { RegisterDto } from '../auth/dto/register.dto';

/**
 * An in-memory stand-in for the repositories the service writes through, so
 * the service logic itself is exercised.
 */
function repositories(seed: User[] = []) {
  const users = new Map<number, User>();
  const roles = new Map<number, UserRoles>();
  seed.forEach((user) => users.set(user.id, user));

  return {
    users,
    roles,
    userRepository: {
      findOne: ({ where }: { where: Record<string, unknown> }) =>
        Promise.resolve(
          [...users.values()].find((user) =>
            Object.entries(where).every(
              ([key, value]) => (user as never)[key] === value,
            ),
          ) ?? null,
        ),
      find: ({ take }: { take: number }) =>
        Promise.resolve([...users.values()].slice(0, take)),
      create: (entity: Partial<User>) => ({ ...entity, id: users.size + 1 }),
      save: (entity: Partial<User>) => {
        users.set(users.size + 1, entity as User);
        return Promise.resolve(entity);
      },
      delete: () => Promise.resolve({ affected: 0 }),
      createQueryBuilder: () => {
        throw new Error('not used in these tests');
      },
    },
    userRolesRepository: {
      save: (entities: UserRoles[]) => {
        entities.forEach((role) => {
          roles.set(roles.size + 1, role);
        });
        return Promise.resolve(entities);
      },
    },
  };
}

function registerDto(overrides: Partial<RegisterDto> = {}): RegisterDto {
  return {
    email: 'alice@example.com',
    username: 'alice',
    name: 'Alice Smith',
    password: 'password123',
    ...overrides,
  } as RegisterDto;
}

describe('UsersService', () => {
  it('is defined', () => {
    const { userRepository, userRolesRepository } = repositories();
    expect(
      new UsersService(userRepository as never, userRolesRepository as never),
    ).toBeDefined();
  });

  it('creates a user with a role and a gravatar', async () => {
    const { userRepository, userRolesRepository, roles } = repositories();
    const service = new UsersService(
      userRepository as never,
      userRolesRepository as never,
    );

    const created = await service.create(registerDto());

    expect(created.username).toBe('alice');
    expect(created.gravatar).toBe(
      'http://www.gravatar.com/avatar/c160f8cc69a4f0bf2b0362752353d060?s=200&r=pg&d=404',
    );
    expect(created.roles).toHaveLength(1);
    expect(roles.size).toBe(1);
  });

  it('refuses to create a username that already exists', async () => {
    const existing = {
      id: 1,
      username: 'alice',
    } as User;
    const { userRepository, userRolesRepository } = repositories([existing]);
    const service = new UsersService(
      userRepository as never,
      userRolesRepository as never,
    );

    await expect(service.create(registerDto())).rejects.toMatchObject({
      status: 406,
    });
  });

  it('looks a user up by username', async () => {
    const { userRepository, userRolesRepository } = repositories([
      { id: 1, username: 'alice' } as User,
    ]);
    const service = new UsersService(
      userRepository as never,
      userRolesRepository as never,
    );

    await expect(service.getByUsername('alice')).resolves.toMatchObject({
      id: 1,
    });
    await expect(service.getByUsername('ghost')).resolves.toBeNull();
  });

  it('refuses to edit a user that does not exist', async () => {
    const { userRepository, userRolesRepository } = repositories();
    const service = new UsersService(
      userRepository as never,
      userRolesRepository as never,
    );

    await expect(
      service.edit({
        username: 'ghost',
        name: 'Ghost',
        email: 'g@example.com',
        password: 'password123',
      } as never),
    ).rejects.toMatchObject({ status: 400 });
  });

  it('refuses to delete a user it cannot find', async () => {
    const { userRepository, userRolesRepository } = repositories();
    const service = new UsersService(
      userRepository as never,
      userRolesRepository as never,
    );

    await expect(service.delete('ghost')).rejects.toMatchObject({
      status: 400,
    });
  });
});
