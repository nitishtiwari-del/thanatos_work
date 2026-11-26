import * as jsonwebtoken from 'jsonwebtoken';

import { IJWTResponseBody } from '../shared/api-types';

import { AppConfig } from '../config/config';
import { UnauthorizedException } from '../http/exceptions';
import { User } from '../users/user.entity';
import { UsersService } from '../users/users.service';
import { LoginDto } from './dto/login.dto';

const dateFormatter = new Intl.DateTimeFormat('en-US', {
  dateStyle: 'long',
  timeStyle: 'short',
});

export class AuthService {
  private readonly expiration: number;
  private readonly secret: string;

  constructor(
    private readonly usersService: UsersService,
    config: AppConfig,
  ) {
    this.expiration = Number(config.WEBTOKEN_EXPIRATION_TIME);
    this.secret = config.WEBTOKEN_ENCRYPTION_KEY;
  }

  async createToken({
    id,
    username,
    name,
    roles,
    email,
  }: User): Promise<IJWTResponseBody> {
    const expiresAt = new Date(Date.now() + this.expiration * 1000);
    return {
      expiration: this.expiration,
      expirationFormatted: dateFormatter.format(expiresAt),
      token: jsonwebtoken.sign(
        { id, username, name, roles, email },
        this.secret,
        { expiresIn: this.expiration },
      ),
    };
  }

  async validateUser({ username, password }: LoginDto): Promise<User> {
    const user = await this.usersService.getByUsernameAndPass(
      username,
      password,
    );

    if (!user) {
      throw new UnauthorizedException(
        'Could not authenticate. Please try again',
      );
    }
    return user;
  }

  /**
   * Verifies a bearer token and returns the user it belongs to. Any failure —
   * a missing or malformed token, a bad signature, an expired token or an
   * unknown user id — answers 401 without a reason.
   */
  async verify(token: string): Promise<User> {
    let payload: { id?: number };
    try {
      payload = jsonwebtoken.verify(token, this.secret) as { id?: number };
    } catch {
      throw new UnauthorizedException();
    }

    const user = await this.usersService.get(Number(payload.id));
    if (!user) {
      throw new UnauthorizedException();
    }
    return user;
  }
}
