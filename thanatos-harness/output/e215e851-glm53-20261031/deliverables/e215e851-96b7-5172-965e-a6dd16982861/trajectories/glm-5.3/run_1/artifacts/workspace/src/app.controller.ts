import { IMessage } from './shared/api-types';

import { AppService } from './app.service';
import { Reply } from './http/reply';
import { Router } from './http/router';

/**
 * App Controller
 */
export class AppController {
  constructor(private readonly appService: AppService) {}

  /** Registers the root route on the application router. */
  register(router: Router): void {
    router.on({
      path: '/api',
      method: 'GET',
      isPublic: true,
      handler: (ctx) => this.getStartingMessage(ctx.reply),
    });
  }

  getStartingMessage(reply: Reply): void {
    const message: IMessage = this.appService.startingMessage();
    reply.send(message);
  }
}
