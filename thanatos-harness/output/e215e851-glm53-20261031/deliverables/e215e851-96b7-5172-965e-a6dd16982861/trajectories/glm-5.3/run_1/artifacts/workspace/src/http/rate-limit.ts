import type { IncomingMessage } from 'http';

import { Reply } from './reply';

interface Bucket {
  current: number;
  ttl: number;
  iterationStartMs: number;
}

/** Error shape the framework's error serialiser turns into the 429 body. */
export class RateLimitError extends Error {
  constructor(
    readonly statusCode: number,
    message: string,
  ) {
    super(message);
    this.name = 'Error';
  }
}

const MAX = 100;
const TIME_WINDOW_MS = 60_000;

/**
 * Per-client-IP limiter counting requests that reached a matched route, with
 * the same headers, window and error body as before: `x-ratelimit-*` plus
 * `retry-after`, and a 429 whose message names the retry delay.
 */
export class RateLimiter {
  /** Upper bound on tracked clients; the previous store evicted the least
   * recently used entry once it held 5000 keys. */
  private static readonly MAX_BUCKETS = 5000;

  private readonly buckets = new Map<string, Bucket>();

  /**
   * Counts the request and adds the rate-limit headers. Returns the error to
   * answer with once the quota is exhausted, or null when the request is
   * allowed.
   */
  consume(req: IncomingMessage, reply: Reply): RateLimitError | null {
    const key = req.socket.remoteAddress ?? 'unknown';
    const now = Date.now();
    const bucket = this.buckets.get(key);

    const current =
      bucket === undefined || bucket.iterationStartMs + TIME_WINDOW_MS <= now
        ? { current: 1, ttl: TIME_WINDOW_MS, iterationStartMs: now }
        : {
            current: bucket.current + 1,
            ttl: TIME_WINDOW_MS - (now - bucket.iterationStartMs),
            iterationStartMs: bucket.iterationStartMs,
          };

    // Refresh insertion order so the eviction below removes idle clients.
    this.buckets.delete(key);
    this.buckets.set(key, current);
    if (this.buckets.size > RateLimiter.MAX_BUCKETS) {
      const oldest = this.buckets.keys().next().value;
      if (oldest !== undefined) {
        this.buckets.delete(oldest);
      }
    }

    const ttlInSeconds = Math.ceil(current.ttl / 1000);
    const remaining = Math.max(0, MAX - current.current);

    reply
      .header('x-ratelimit-limit', MAX)
      .header('x-ratelimit-remaining', remaining)
      .header('x-ratelimit-reset', ttlInSeconds);

    if (current.current > MAX) {
      reply
        .header('x-ratelimit-remaining', 0)
        .header('retry-after', ttlInSeconds);
      return new RateLimitError(
        429,
        `Rate limit exceeded, retry in ${formatDelay(current.ttl)}`,
      );
    }

    return null;
  }
}

/** Formats the retry delay the way the limiter always phrased it. */
function formatDelay(ttlMs: number): string {
  const abs = Math.abs(ttlMs);
  if (abs < 1000) {
    return `${ttlMs} ms`;
  }
  const seconds = round(abs / 1000);
  if (abs < 60_000) {
    return `${seconds} second${seconds === 1 ? '' : 's'}`;
  }
  const minutes = round(abs / 60_000);
  return `${minutes} minute${minutes === 1 ? '' : 's'}`;
}

function round(value: number): number {
  return Number.isInteger(value) ? value : Math.trunc(value + 0.5);
}
