import { IGenericMessageBody } from '../shared/api-types';

import { CheckPolicies } from '../casl/check-policies.decorator';
import { DeleteUserPolicyHandler } from '../casl/policy-handlers';
import { BadRequestException } from '../http/exceptions';
import { Reply } from '../http/reply';
import { RequestContext, Router } from '../http/router';
import { validateBody } from '../http/validation';
import { PatchUserDto } from './dto/patch-user.dto';
import { UsersService } from './users.service';

/**
 * Users Controller
 */
export class UsersController {
  constructor(private readonly usersService: UsersService) {}

  /** Registers the user routes on the application router. */
  register(router: Router): void {
    router.on({
      path: '/api/v1/users/user',
      method: 'GET',
      handler: (ctx) => this.getUser(ctx),
    });
    router.on({
      path: '/api/v1/users/:username',
      method: 'GET',
      handler: (ctx) => this.getUserByUsername(ctx.reply, ctx.params.username),
    });
    router.on({
      path: '/api/v1/users',
      method: 'PATCH',
      bodyDto: PatchUserDto,
      handler: (ctx) => this.patchUser(ctx.reply, ctx.body),
    });
    router.on({
      path: '/api/v1/users/:username',
      method: 'DELETE',
      ...CheckPolicies(new DeleteUserPolicyHandler()),
      handler: (ctx) =>
        this.deleteUserByUsername(ctx.reply, ctx.params.username),
    });
  }

  /** Returns the user the request was authenticated for. */
  private getUser(ctx: RequestContext): void {
    ctx.reply.send(ctx.user);
  }

  private async getUserByUsername(
    reply: Reply,
    username: string,
  ): Promise<void> {
    const user = await this.usersService.getByUsername(username);
    if (!user) {
      throw new BadRequestException(
        'The user with that username could not be found.',
      );
    }
    reply.send(user);
  }

  private async patchUser(reply: Reply, body: unknown): Promise<void> {
    const payload = await validateBody(body, PatchUserDto);
    const user = await this.usersService.edit(payload);
    reply.send(user);
  }

  private async deleteUserByUsername(
    reply: Reply,
    username: string,
  ): Promise<void> {
    const message: IGenericMessageBody =
      await this.usersService.delete(username);
    reply.send(message);
  }
}
