import { IJWTResponseBody } from '../shared/api-types';

import { RegisterDto } from './dto/register.dto';
import { UsersService } from '../users/users.service';
import { AuthService } from './auth.service';
import { LoginDto } from './dto/login.dto';
import { Reply } from '../http/reply';
import { Router } from '../http/router';
import { validateBody } from '../http/validation';

/**
 * Authentication Controller
 */
export class AuthController {
  constructor(
    private readonly authService: AuthService,
    private readonly usersService: UsersService,
  ) {}

  /** Registers the authentication routes on the application router. */
  registerRoutes(router: Router): void {
    router.on({
      path: '/api/v1/auth/login',
      method: 'POST',
      isPublic: true,
      bodyDto: LoginDto,
      handler: (ctx) => this.login(ctx.reply, ctx.body),
    });
    router.on({
      path: '/api/v1/auth/register',
      method: 'POST',
      isPublic: true,
      bodyDto: RegisterDto,
      handler: (ctx) => this.register(ctx.reply, ctx.body),
    });
  }

  /**
   * Login route to validate and create tokens for users
   * @param {LoginDto} payload the login dto
   */
  private async login(reply: Reply, body: unknown): Promise<void> {
    const payload = await validateBody(body, LoginDto);
    const user = await this.authService.validateUser(payload);
    const token: IJWTResponseBody = await this.authService.createToken(user);
    reply.status(201).send(token);
  }

  /**
   * Authentication route to register
   * @param {RegisterDto} payload the registration dto
   */
  private async register(reply: Reply, body: unknown): Promise<void> {
    const payload = await validateBody(body, RegisterDto);
    const user = await this.usersService.create(payload);
    const token: IJWTResponseBody = await this.authService.createToken(user);
    reply.status(201).send(token);
  }
}
