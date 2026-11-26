import type { Readable } from 'stream';
import type { ServerResponse } from 'http';

const JSON_CONTENT_TYPE = 'application/json; charset=utf-8';
const PLAIN_TEXT_CONTENT_TYPE = 'text/plain; charset=utf-8';

/**
 * Collects response headers the way the previous framework did: headers set
 * through this object are kept in a map with lower-cased names and are only
 * written to the socket when the response is sent. Handlers that take over the
 * raw socket (the MCP streamable-HTTP transport) therefore bypass them, which
 * is exactly the behaviour clients observed before.
 */
export class Reply {
  private readonly headers: Record<string, string | number> = {};

  constructor(
    readonly raw: ServerResponse,
    private statusCode = 200,
  ) {}

  get code(): number {
    return this.statusCode;
  }

  get headersSent(): boolean {
    return this.raw.headersSent;
  }

  status(status: number): this {
    this.statusCode = status;
    return this;
  }

  header(name: string, value: string | number): this {
    this.headers[name.toLowerCase()] = value;
    return this;
  }

  getHeader(name: string): string | number | undefined {
    return this.headers[name.toLowerCase()];
  }

  hasHeader(name: string): boolean {
    return this.headers[name.toLowerCase()] !== undefined;
  }

  removeHeader(name: string): this {
    delete this.headers[name.toLowerCase()];
    return this;
  }

  type(contentType: string): this {
    return this.header('content-type', contentType);
  }

  /** Ends the response without a body, keeping the collected headers. */
  end(): void {
    if (!this.raw.headersSent) {
      this.raw.writeHead(this.statusCode, this.headers);
    }
    this.raw.end();
  }

  /**
   * Writes the collected headers and pipes the stream to the socket. Used for
   * file responses, where the body is not buffered in memory.
   */
  sendStream(stream: Readable): Promise<void> {
    return new Promise((resolvePromise, rejectPromise) => {
      const res = this.raw;
      if (res.headersSent) {
        rejectPromise(new Error('Response already sent'));
        return;
      }
      for (const [key, value] of Object.entries(this.headers)) {
        res.setHeader(key, value);
      }
      res.writeHead(this.statusCode);

      let settled = false;
      const finish = (error?: Error | null): void => {
        if (settled) {
          return;
        }
        settled = true;
        stream.unpipe(res);
        if (error) {
          rejectPromise(error);
          return;
        }
        resolvePromise();
      };

      stream.on('error', finish);
      res.on('close', () => finish());
      res.on('finish', () => finish());
      stream.pipe(res);
    });
  }

  /**
   * Serialises and writes the payload. Objects become JSON with the default
   * JSON content type; strings keep the content type they were given (or fall
   * back to plain text). Empty bodies keep the status line bare.
   */
  send(payload?: unknown): void {
    const body = this.serialize(payload);
    if (body !== undefined) {
      const existing = this.getHeader('content-length');
      const length = String(Buffer.byteLength(body));
      if (
        !existing ||
        (this.raw.req?.method !== 'HEAD' && existing !== length)
      ) {
        this.headers['content-length'] = length;
      }
    } else if (
      this.statusCode >= 200 &&
      this.statusCode !== 204 &&
      this.statusCode !== 304 &&
      this.raw.req?.method !== 'HEAD'
    ) {
      this.headers['content-length'] = '0';
    }

    if (!this.raw.headersSent) {
      this.raw.writeHead(this.statusCode, this.headers);
    }
    if (body !== undefined) {
      this.raw.write(body);
    }
    this.raw.end();
  }

  private serialize(payload?: unknown): string | Buffer | undefined {
    if (payload === undefined || payload === null) {
      return undefined;
    }
    const contentType = this.getHeader('content-type') as string | undefined;

    if (contentType === undefined && typeof payload === 'string') {
      this.headers['content-type'] = PLAIN_TEXT_CONTENT_TYPE;
      return payload;
    }

    if (contentType === undefined || contentType.includes('json')) {
      if (contentType === undefined) {
        this.headers['content-type'] = JSON_CONTENT_TYPE;
      } else if (!contentType.includes('charset')) {
        const trimmed = contentType.trim();
        this.headers['content-type'] = trimmed.endsWith(';')
          ? `${trimmed} charset=utf-8`
          : `${trimmed}; charset=utf-8`;
      }
      // A JSON content type also accepts an already serialised payload.
      return typeof payload === 'string' ? payload : JSON.stringify(payload);
    }

    // A non-JSON content type requires a textual payload.
    if (typeof payload !== 'string' && !Buffer.isBuffer(payload)) {
      throw new Error('Invalid payload type for a non-JSON response');
    }
    return payload;
  }
}
