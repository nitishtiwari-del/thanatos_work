import { format } from '@lukeed/ms';
import type { RequestHandler } from 'express';

import { StatusCodeError } from './exceptions';
import { setPendingHeader } from './reply';

const MAX_REQUESTS = 100;
const TIME_WINDOW_MS = 60_000;
/** Upper bound on tracked clients, so a flood of unique peers cannot grow the store without end. */
const MAX_TRACKED_KEYS = 5000;

interface Counter {
  current: number;
  ttl: number;
  iterationStartMs: number;
}

/**
 * Fixed window counter per client, evicting the least recently touched entries
 * once the store is full. Windows expire lazily, so no timers are kept alive.
 */
class RateLimitStore {
  private readonly counters = new Map<string, Counter>();

  constructor(
    private readonly max: number,
    private readonly timeWindow: number,
    private readonly maxKeys: number,
  ) {}

  increment(key: string): Counter {
    const nowInMs = Date.now();
    const existing = this.counters.get(key);
    let counter: Counter;

    if (!existing) {
      counter = { current: 1, ttl: this.timeWindow, iterationStartMs: nowInMs };
    } else if (existing.iterationStartMs + this.timeWindow <= nowInMs) {
      counter = { current: 1, ttl: this.timeWindow, iterationStartMs: nowInMs };
    } else {
      counter = {
        current: existing.current + 1,
        ttl: this.timeWindow - (nowInMs - existing.iterationStartMs),
        iterationStartMs: existing.iterationStartMs,
      };
      this.counters.delete(key);
    }

    this.counters.set(key, counter);
    this.evictOverflow();
    return counter;
  }

  isExceeded(counter: Counter): boolean {
    return counter.current > this.max;
  }

  remaining(counter: Counter): number {
    return Math.max(0, this.max - counter.current);
  }

  private evictOverflow(): void {
    while (this.counters.size > this.maxKeys) {
      const oldest = this.counters.keys().next();
      if (oldest.done) {
        return;
      }
      this.counters.delete(oldest.value);
    }
  }
}

/**
 * Per-client request budget.
 *
 * This is wired into the pipeline of each registered route rather than
 * globally, so requests that do not resolve to a route (and preflights, which
 * are answered earlier) neither consume budget nor report the counters.
 */
export function rateLimitMiddleware(): RequestHandler {
  const store = new RateLimitStore(
    MAX_REQUESTS,
    TIME_WINDOW_MS,
    MAX_TRACKED_KEYS,
  );

  return (req, res, next) => {
    const counter = store.increment(req.ip ?? '');
    const ttlInSeconds = Math.ceil(counter.ttl / 1000);

    setPendingHeader(res, 'x-ratelimit-limit', MAX_REQUESTS);

    if (!store.isExceeded(counter)) {
      setPendingHeader(res, 'x-ratelimit-remaining', store.remaining(counter));
      setPendingHeader(res, 'x-ratelimit-reset', ttlInSeconds);
      next();
      return;
    }

    setPendingHeader(res, 'x-ratelimit-remaining', 0);
    setPendingHeader(res, 'x-ratelimit-reset', ttlInSeconds);
    setPendingHeader(res, 'retry-after', ttlInSeconds);

    next(
      new StatusCodeError(
        429,
        `Rate limit exceeded, retry in ${format(ttlInSeconds * 1000, true)}`,
      ),
    );
  };
}
