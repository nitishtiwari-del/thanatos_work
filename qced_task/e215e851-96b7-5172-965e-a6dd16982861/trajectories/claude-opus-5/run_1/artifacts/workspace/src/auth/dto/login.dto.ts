import { IsAlphanumeric, IsNotEmpty, MinLength } from 'class-validator';

/**
 * Login Dto Class
 */
export class LoginDto {
  /**
   * Username field
   */
  @IsAlphanumeric()
  @IsNotEmpty()
  username: string;

  /**
   * Password field
   */
  @IsNotEmpty()
  @MinLength(8)
  password: string;
}
