import * as crypto from 'crypto';

import {
  BadRequestException,
  NotAcceptableException,
} from '../http/exceptions';
import { buildUser, createFakeRepositories } from '../testing/repositories';
import { UsersService } from './users.service';

function createService(seed = [buildUser()]) {
  const repositories = createFakeRepositories(seed);
  return {
    repositories,
    service: new UsersService(repositories.users, repositories.userRoles),
  };
}

describe('UsersService', () => {
  it('finds a user by username', async () => {
    const { service } = createService();

    await expect(service.getByUsername('alice')).resolves.toMatchObject({
      username: 'alice',
    });
    await expect(service.getByUsername('nobody')).resolves.toBeNull();
  });

  it('creates a user with a sudo role and a gravatar url', async () => {
    const { service, repositories } = createService([]);

    const created = await service.create({
      email: 'new@example.com',
      username: 'newbie',
      name: 'New Bie',
      password: 'password1',
    });

    expect(created.username).toBe('newbie');
    expect(created.gravatar).toBe(
      `http://www.gravatar.com/avatar/${crypto
        .createHash('md5')
        .update('new@example.com')
        .digest('hex')}?s=200&r=pg&d=404`,
    );
    expect(repositories.storedRoles).toHaveLength(1);
    expect(repositories.storedRoles[0]).toHaveLength(1);
  });

  it('refuses to create a user whose username is taken', async () => {
    const { service } = createService();

    await expect(
      service.create({
        email: 'alice@example.com',
        username: 'alice',
        name: 'Alice A',
        password: 'password1',
      }),
    ).rejects.toBeInstanceOf(NotAcceptableException);
  });

  it('hashes the password when editing a user', async () => {
    const { service } = createService();

    const edited = await service.edit({
      email: 'alice2@example.com',
      username: 'alice',
      name: 'Alice Two',
      password: 'password2',
    });

    expect(edited.name).toBe('Alice Two');
    expect(edited.email).toBe('alice2@example.com');
    expect(edited.password).toBe(
      crypto.createHmac('sha256', 'password2').digest('hex'),
    );
  });

  it('refuses to edit a user that does not exist', async () => {
    const { service } = createService([]);

    await expect(
      service.edit({
        email: 'nobody@example.com',
        username: 'nobody',
        name: 'No Body',
        password: 'password1',
      }),
    ).rejects.toBeInstanceOf(BadRequestException);
  });

  it('reports the outcome of a deletion', async () => {
    const { service } = createService();

    await expect(service.delete('alice')).resolves.toEqual({
      message: 'Deleted alice from records',
    });
    await expect(service.delete('alice')).rejects.toBeInstanceOf(
      BadRequestException,
    );
  });

  it('caps the listing at the requested limit', async () => {
    const { service } = createService([
      buildUser({ id: 1, username: 'alice' }),
      buildUser({ id: 2, username: 'bob' }),
      buildUser({ id: 3, username: 'carl' }),
    ]);

    await expect(service.list(2)).resolves.toHaveLength(2);
  });
});
