import type { IncomingMessage } from 'http';
import { RateLimiter } from './rate-limit';
import { Reply } from './reply';

function request(address = '127.0.0.1'): IncomingMessage {
  return { socket: { remoteAddress: address } } as unknown as IncomingMessage;
}

/** A reply stub whose header calls can be chained, like the real one. */
function reply(): Reply {
  const stub: { header: jest.Mock } = { header: jest.fn() };
  stub.header.mockReturnValue(stub);
  return stub as unknown as Reply;
}

describe('RateLimiter', () => {
  it('allows a request and adds the rate limit headers', () => {
    const limiter = new RateLimiter();
    const headers = reply();

    expect(limiter.consume(request(), headers)).toBeNull();
    expect(headers.header).toHaveBeenCalledWith('x-ratelimit-remaining', 99);
  });

  it('counts down to zero and then answers with the limit error', () => {
    const limiter = new RateLimiter();
    const address = '10.0.0.1';
    let error: unknown = null;

    for (let i = 0; i < 101; i++) {
      error = limiter.consume(request(address), reply());
    }

    expect(error).toBeInstanceOf(Error);
    expect(error).toMatchObject({
      statusCode: 429,
      message: expect.stringMatching(
        /^Rate limit exceeded, retry in (1 minute|\d+ seconds)$/,
      ),
    });
  });

  it('tracks clients separately', () => {
    const limiter = new RateLimiter();
    for (let i = 0; i < 100; i++) {
      expect(limiter.consume(request('10.0.0.2'), reply())).toBeNull();
    }
    expect(limiter.consume(request('10.0.0.3'), reply())).toBeNull();
  });

  it('reports the remaining seconds in the retry message', () => {
    const limiter = new RateLimiter();
    const address = '10.0.0.4';
    for (let i = 0; i < 100; i++) {
      limiter.consume(request(address), reply());
    }
    const error = limiter.consume(request(address), reply()) as {
      message: string;
    };
    expect(error.message).toMatch(/retry in (1 minute|\d+ seconds)/);
  });
});
