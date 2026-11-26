import { AppController } from './app.controller';
import { AppService } from './app.service';
import { createSilentLogger } from './testing/logger';

describe('AppController', () => {
  const controller = new AppController(new AppService(createSilentLogger()));

  it('points callers at the documentation', () => {
    expect(controller.getStartingMessage()).toEqual({
      message: 'Welcome to api! Navigate to api/v1/docs for documentation.',
    });
  });
});
