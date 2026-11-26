import { BadRequestException, HttpException } from '../http/exceptions';
import { buildUser, createFakeRepositories } from '../testing/repositories';
import { UsersController } from './users.controller';
import { UsersService } from './users.service';

function createController(seed = [buildUser()]): UsersController {
  const repositories = createFakeRepositories(seed);
  return new UsersController(
    new UsersService(repositories.users, repositories.userRoles),
  );
}

describe('UsersController', () => {
  it('returns the authenticated user unchanged', () => {
    const user = buildUser();

    expect(createController().getUser(user)).toBe(user);
  });

  it('looks a user up by username', async () => {
    await expect(
      createController().getUserByUsername('alice'),
    ).resolves.toMatchObject({ username: 'alice' });
  });

  it('reports an unknown username as a bad request', async () => {
    await expect(
      createController().getUserByUsername('nobody'),
    ).rejects.toBeInstanceOf(BadRequestException);
  });

  it('validates the patch payload before touching the database', async () => {
    const error = await createController()
      .patchUser({ username: 'alice' })
      .catch((caught: unknown) => caught);

    expect(error).toBeInstanceOf(HttpException);
    expect((error as HttpException).getResponse()).toEqual({
      message: [
        'email should not be empty',
        'email must be an email',
        'name should not be empty',
        'name must match /^[a-zA-Z ]+$/ regular expression',
        'password must be longer than or equal to 8 characters',
        'password should not be empty',
      ],
      error: 'Bad Request',
      statusCode: 400,
    });
  });

  it('deletes a user by username', async () => {
    await expect(
      createController().deleteUserByUsername('alice'),
    ).resolves.toEqual({ message: 'Deleted alice from records' });
  });
});
