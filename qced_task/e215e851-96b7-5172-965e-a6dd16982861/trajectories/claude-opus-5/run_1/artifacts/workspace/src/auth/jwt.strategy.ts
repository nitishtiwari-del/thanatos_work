import {
  ExtractJwt,
  Strategy,
  StrategyOptionsWithoutRequest,
  VerifiedCallback,
} from 'passport-jwt';

import { UnauthorizedException } from '../http/exceptions';
import { User } from '../users/user.entity';
import { UsersService } from '../users/users.service';

interface JwtPayload {
  id: number;
  iat: number;
  exp: number;
}

/**
 * Bearer token strategy: resolves the signed token back to the user it was
 * issued for, so handlers always see a live entity rather than token claims.
 */
export class JwtStrategy extends Strategy {
  constructor(
    secret: string | undefined,
    private readonly usersService: UsersService,
  ) {
    if (!secret) {
      throw new Error('WEBTOKEN_ENCRYPTION_KEY is not configured');
    }
    super(
      {
        jwtFromRequest: ExtractJwt.fromAuthHeaderAsBearerToken(),
        ignoreExpiration: false,
        secretOrKey: secret,
      } satisfies StrategyOptionsWithoutRequest,
      (payload: JwtPayload, done: VerifiedCallback) => {
        this.validate(payload).then(
          (user) => done(null, user),
          (error: unknown) => done(error),
        );
      },
    );
  }

  async validate({ id }: JwtPayload): Promise<User> {
    const user = await this.usersService.get(id);
    if (!user) {
      throw new UnauthorizedException();
    }
    return user;
  }
}
