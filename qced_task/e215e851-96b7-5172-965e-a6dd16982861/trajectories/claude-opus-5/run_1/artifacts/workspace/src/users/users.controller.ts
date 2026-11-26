import { IGenericMessageBody } from '../shared/api-types';

import { BadRequestException } from '../http/exceptions';
import { validatePayload } from '../http/validation';
import { PatchUserDto } from './dto/patch-user.dto';
import { User } from './user.entity';
import { UsersService } from './users.service';

export class UsersController {
  constructor(private readonly usersService: UsersService) {}

  /** Returns the authenticated user behind the presented bearer token */
  getUser(user: User): User {
    return user;
  }

  async getUserByUsername(username: string): Promise<User> {
    const user = await this.usersService.getByUsername(username);
    if (!user) {
      throw new BadRequestException(
        'The user with that username could not be found.',
      );
    }
    return user;
  }

  async patchUser(body: unknown): Promise<User> {
    const payload = await validatePayload(PatchUserDto, body);
    return this.usersService.edit(payload);
  }

  async deleteUserByUsername(username: string): Promise<IGenericMessageBody> {
    return this.usersService.delete(username);
  }
}
