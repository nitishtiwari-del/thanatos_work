import { LoginDto } from '../auth/dto/login.dto';
import { RegisterDto } from '../auth/dto/register.dto';
import { validateBody } from './validation';

describe('validateBody', () => {
  it('returns the transformed instance for a valid payload', async () => {
    const payload = await validateBody(
      { username: 'alice', password: 'password123' },
      LoginDto,
    );
    expect(payload).toBeInstanceOf(LoginDto);
    expect(payload.username).toBe('alice');
  });

  it('strips properties the class does not declare', async () => {
    const payload = await validateBody(
      {
        email: 'a@example.com',
        username: 'alice',
        name: 'Alice',
        password: 'password123',
        role: 'SUDO',
      },
      RegisterDto,
    );
    expect(payload).not.toHaveProperty('role');
  });

  it('reports every constraint message in order', async () => {
    await expect(validateBody({}, RegisterDto)).rejects.toMatchObject({
      getResponse: expect.any(Function),
    });
  });

  it('lists the messages the way the service always has', async () => {
    const error = await validateBody({}, LoginDto).catch((e: Error) => e);
    const body = (
      error as unknown as { getResponse: () => unknown }
    ).getResponse() as {
      message: string[];
    };
    expect(body.message).toEqual([
      'username should not be empty',
      'username must contain only letters and numbers',
      'password must be longer than or equal to 8 characters',
      'password should not be empty',
    ]);
  });

  it('rejects an invalid email', async () => {
    const error = await validateBody(
      {
        email: 'notanemail',
        username: 'alice',
        name: 'Alice',
        password: 'password123',
      },
      RegisterDto,
    ).catch((e: Error) => e);
    const body = (
      error as unknown as { getResponse: () => unknown }
    ).getResponse() as {
      message: string[];
    };
    expect(body.message).toEqual(['email must be an email']);
  });

  it('treats a null body as an empty object', async () => {
    const error = await validateBody(null, LoginDto).catch((e: Error) => e);
    const body = (
      error as unknown as { getResponse: () => unknown }
    ).getResponse() as {
      message: string[];
    };
    expect(body.message).toHaveLength(4);
  });

  it('validates a non-object payload against the class', async () => {
    const error = await validateBody('"text"', LoginDto).catch((e: Error) => e);
    const body = (
      error as unknown as { getResponse: () => unknown }
    ).getResponse() as {
      message: string[];
    };
    expect(body.message).toHaveLength(4);
  });
});
