import { IMessage } from './shared/api-types';

import { AppService } from './app.service';

/**
 * Application Controller
 */
export class AppController {
  constructor(private readonly appService: AppService) {}

  /**
   * Root route, publicly reachable, used as a liveness/landing message
   */
  getStartingMessage(): IMessage {
    return this.appService.startingMessage();
  }
}
