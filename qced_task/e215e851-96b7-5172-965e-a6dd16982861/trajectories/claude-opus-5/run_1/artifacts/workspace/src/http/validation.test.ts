import { RegisterDto } from '../auth/dto/register.dto';
import { HttpException } from './exceptions';
import { validatePayload } from './validation';

async function messagesFor(payload: unknown): Promise<unknown> {
  const error = await validatePayload(RegisterDto, payload).catch(
    (caught: unknown) => caught,
  );
  expect(error).toBeInstanceOf(HttpException);
  return (error as HttpException).getResponse().message;
}

describe('validatePayload', () => {
  it('accepts and returns a valid payload', async () => {
    await expect(
      validatePayload(RegisterDto, {
        email: 'a@b.com',
        username: 'alice',
        name: 'Alice A',
        password: 'password1',
      }),
    ).resolves.toEqual({
      email: 'a@b.com',
      username: 'alice',
      name: 'Alice A',
      password: 'password1',
    });
  });

  it('strips properties that are not part of the dto', async () => {
    await expect(
      validatePayload(RegisterDto, {
        email: 'a@b.com',
        username: 'alice',
        name: 'Alice A',
        password: 'password1',
        roles: [{ role: 'SUDO' }],
        extra: 'x',
      }),
    ).resolves.toEqual({
      email: 'a@b.com',
      username: 'alice',
      name: 'Alice A',
      password: 'password1',
    });
  });

  it('reports every broken constraint', async () => {
    await expect(
      messagesFor({
        email: 'nope',
        username: 'a-b',
        name: 'X1',
        password: 'short',
      }),
    ).resolves.toEqual([
      'email must be an email',
      'username must contain only letters and numbers',
      'name must match /^[a-zA-Z ]+$/ regular expression',
      'password must be longer than or equal to 8 characters',
    ]);
  });

  it('treats a missing payload as an empty object', async () => {
    const expected = [
      'email should not be empty',
      'email must be an email',
      'username should not be empty',
      'username must contain only letters and numbers',
      'name should not be empty',
      'name must match /^[a-zA-Z ]+$/ regular expression',
      'password must be longer than or equal to 8 characters',
      'password should not be empty',
    ];

    await expect(messagesFor(undefined)).resolves.toEqual(expected);
    await expect(messagesFor(null)).resolves.toEqual(expected);
    await expect(messagesFor({})).resolves.toEqual(expected);
  });

  it('reports a payload that is not an object as entirely missing', async () => {
    await expect(messagesFor('hi')).resolves.toContain(
      'email should not be empty',
    );
    await expect(messagesFor(5)).resolves.toContain(
      'email should not be empty',
    );
    await expect(messagesFor([1, 2])).resolves.toContain(
      'email should not be empty',
    );
  });
});
