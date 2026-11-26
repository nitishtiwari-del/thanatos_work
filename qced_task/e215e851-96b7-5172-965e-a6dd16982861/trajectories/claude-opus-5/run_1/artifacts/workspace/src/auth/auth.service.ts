import * as jwt from 'jsonwebtoken';

import { IJWTResponseBody } from '../shared/api-types';

import { UnauthorizedException } from '../http/exceptions';
import { User } from '../users/user.entity';
import { UsersService } from '../users/users.service';
import { LoginDto } from './dto/login.dto';

const dateFormatter = new Intl.DateTimeFormat('en-US', {
  dateStyle: 'long',
  timeStyle: 'short',
});

export interface JwtOptions {
  secret: string;
  expiresIn: number;
}

export class AuthService {
  private readonly expiration: number;

  constructor(
    private readonly jwtOptions: JwtOptions,
    private readonly usersService: UsersService,
  ) {
    this.expiration = jwtOptions.expiresIn;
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
      token: jwt.sign(
        { id, username, name, roles, email },
        this.jwtOptions.secret,
        {
          expiresIn: this.expiration,
        },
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
}
