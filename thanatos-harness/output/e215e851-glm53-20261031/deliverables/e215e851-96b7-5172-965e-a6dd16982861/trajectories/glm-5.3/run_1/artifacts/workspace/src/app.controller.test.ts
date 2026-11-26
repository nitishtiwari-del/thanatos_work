import { AppController } from './app.controller';
import { AppService } from './app.service';
import { Reply } from './http/reply';
import { Router } from './http/router';

describe('AppController', () => {
  it('registers the root route and answers with the welcome message', async () => {
    const logger = { info: jest.fn() } as never;
    const controller = new AppController(new AppService(logger));
    const router = new Router();
    controller.register(router);

    const { match } = router.find('GET', '/api');
    expect(match).not.toBeNull();

    const res = {
      req: { method: 'GET' },
      headers: {},
      statusCode: 200,
      headersSent: false,
      body: '',
      writeHead(status: number, headers: Record<string, unknown>) {
        res.statusCode = status;
        res.headers = headers;
        res.headersSent = true;
      },
      write(chunk: string) {
        res.body += chunk;
        return true;
      },
      end() {
        res.headersSent = true;
      },
    };

    await match?.handler({
      reply: new Reply(res as never),
      req: {} as never,
      url: '/api',
      params: {},
      query: {},
      body: undefined,
    });

    expect(res.statusCode).toBe(200);
    expect(JSON.parse(res.body)).toEqual({
      message: 'Welcome to api! Navigate to api/v1/docs for documentation.',
    });
  });

  it('leaves the route public', () => {
    const controller = new AppController(
      new AppService({ info: jest.fn() } as never),
    );
    const router = new Router();
    controller.register(router);

    expect(router.find('GET', '/api').match?.isPublic).toBe(true);
  });

  it('does not register the route for any other method', () => {
    const controller = new AppController(
      new AppService({ info: jest.fn() } as never),
    );
    const router = new Router();
    controller.register(router);

    expect(router.find('POST', '/api').match).toBeNull();
    expect(router.find('PUT', '/api').match).toBeNull();
  });
});

describe('AppService', () => {
  it('logs the call and returns the message', () => {
    const info = jest.fn();
    const message = new AppService({ info } as never).startingMessage();

    expect(message).toEqual({
      message: 'Welcome to api! Navigate to api/v1/docs for documentation.',
    });
    expect(info).toHaveBeenCalled();
  });
});
