import { Repository } from 'typeorm';

import { UserRoles } from '../users/user-role.entity';
import { User } from '../users/user.entity';

/**
 * In-memory stand-ins for the TypeORM repositories.
 *
 * Unit tests cannot talk to a live MySQL server, so only the repository
 * boundary is replaced; everything above it - the services, controllers,
 * guards and validation - runs its real code.
 */
export interface FakeRepositories {
  users: Repository<User>;
  userRoles: Repository<UserRoles>;
  stored: User[];
  storedRoles: UserRoles[][];
}

export function createFakeRepositories(seed: User[] = []): FakeRepositories {
  const stored = [...seed];
  const storedRoles: UserRoles[][] = [];

  /** Chainable stand-in for the query builder used to authenticate a user. */
  const createQueryBuilder = () => {
    let criteria: { username?: string; password?: string } = {};
    const builder = {
      leftJoinAndSelect: () => builder,
      where: (_clause: string, values: typeof criteria) => {
        criteria = values;
        return builder;
      },
      getOne: async () =>
        stored.find(
          (user) =>
            user.username === criteria.username &&
            user.password === criteria.password,
        ) ?? null,
    };
    return builder;
  };

  const users = {
    createQueryBuilder,
    findOne: async ({ where }: { where: Partial<User> }) =>
      stored.find((user) =>
        Object.entries(where).every(
          ([key, value]) => user[key as keyof User] === value,
        ),
      ) ?? null,
    find: async ({ take }: { take?: number } = {}) => stored.slice(0, take),
    create: (payload: Partial<User>) => Object.assign(new User(), payload),
    save: async (user: User) => {
      const index = stored.findIndex((candidate) => candidate.id === user.id);
      if (index === -1) {
        stored.push(Object.assign(user, { id: stored.length + 1 }));
      } else {
        stored[index] = user;
      }
      return user;
    },
    delete: async ({ username }: { username: string }) => {
      const index = stored.findIndex((user) => user.username === username);
      if (index === -1) {
        return { affected: 0, raw: [] };
      }
      stored.splice(index, 1);
      return { affected: 1, raw: [] };
    },
  } as unknown as Repository<User>;

  const userRoles = {
    save: async (roles: UserRoles[]) => {
      storedRoles.push(roles);
      return roles;
    },
  } as unknown as Repository<UserRoles>;

  return { users, userRoles, stored, storedRoles };
}

/** Builds a persisted-looking user for tests. */
export function buildUser(overrides: Partial<User> = {}): User {
  return Object.assign(new User(), {
    id: 1,
    username: 'alice',
    name: 'Alice A',
    email: 'alice@example.com',
    gravatar: 'http://www.gravatar.com/avatar/alice',
    roles: [],
    ...overrides,
  });
}
