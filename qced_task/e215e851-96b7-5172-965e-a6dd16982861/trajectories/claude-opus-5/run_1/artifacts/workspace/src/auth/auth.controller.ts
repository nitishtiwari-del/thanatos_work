import { IJWTResponseBody } from '../shared/api-types';

import { validatePayload } from '../http/validation';
import { UsersService } from '../users/users.service';
import { AuthService } from './auth.service';
import { LoginDto } from './dto/login.dto';
import { RegisterDto } from './dto/register.dto';

/**
 * Authentication Controller
 */
export class AuthController {
  /**
   * Constructor
   * @param {AuthService} authService authentication service
   * @param {UsersService} usersService users service
   */
  constructor(
    private readonly authService: AuthService,
    private readonly usersService: UsersService,
  ) {}

  /**
   * Login route to validate and create tokens for users
   * @param {unknown} body the raw request payload, validated as a login dto
   */
  async login(body: unknown): Promise<IJWTResponseBody> {
    const payload = await validatePayload(LoginDto, body);
    const user = await this.authService.validateUser(payload);
    return this.authService.createToken(user);
  }

  /**
   * Authentication route to register
   * @param {unknown} body the raw request payload, validated as a register dto
   */
  async register(body: unknown): Promise<IJWTResponseBody> {
    const payload = await validatePayload(RegisterDto, body);
    const user = await this.usersService.create(payload);
    return this.authService.createToken(user);
  }
}
