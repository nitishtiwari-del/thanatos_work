/**
 * Response writing, reproducing what the servlet container and the Spring Security header
 * writers put on the wire.
 *
 * Two things are worth spelling out, because they shape almost every response:
 *
 *  - **Security headers.** `HeaderWriterFilter` writes its headers when the response commits,
 *    so they are on successful responses *and* on rejections raised anywhere inside the filter
 *    chain — but not on a request target the container rejected before the chain ran.
 *
 *  - **`sendError` bodies are empty.** Every rejection in the original goes through
 *    `HttpServletResponse#sendError`, which makes the container dispatch to the `/error` page.
 *    With Spring Security on the classpath, that dispatch is gated: the error page is only
 *    rendered when the dispatch is authorized, and at that moment the security context has
 *    already been cleared, so it never is. The status code is preserved and the body stays
 *    empty — which is also why none of the `sendError` reason phrases are observable.
 */

/** The buffer the container flushes through; a larger body switches to chunked encoding. */
const RESPONSE_BUFFER_SIZE = 8192;

/** The connector's keep-alive timeout, which it advertises when the client asks for one. */
const KEEP_ALIVE_TIMEOUT_SECONDS = 60;

/** Spring Security's default header writers, in the order they run. */
const SECURITY_HEADERS = [
  ['X-Content-Type-Options', 'nosniff'],
  ['X-XSS-Protection', '0'],
  ['Cache-Control', 'no-cache, no-store, max-age=0, must-revalidate'],
  ['Pragma', 'no-cache'],
  ['Expires', '0'],
  // `frameOptions(frame -> frame.sameOrigin())` in WebSecurityConfig.
  ['X-Frame-Options', 'SAMEORIGIN'],
];

export class ServletResponse {
  #request;
  #response;
  #committed = false;

  constructor(request, response) {
    this.#request = request;
    this.#response = response;
  }

  get committed() {
    return this.#committed;
  }

  /**
   * Writes a response produced by the application: the security headers, then the headers the
   * handler set, then the body.
   *
   * @param {number} status
   * @param {object} [options]
   * @param {string|Buffer|null} [options.body]
   * @param {string|null} [options.contentType] value for the `Content-Type` header
   * @param {boolean} [options.knownContentLength] whether the converter sets `Content-Length`
   *        itself (the string converter does, Jackson does not)
   * @param {Array<[string, string]>} [options.headers] additional headers, in order
   */
  send(status, options = {}) {
    const { body = null, contentType = null, knownContentLength = false, headers = [] } = options;
    const payload = body === null ? null : Buffer.isBuffer(body) ? body : Buffer.from(body, 'utf8');
    this.#write(status, [...SECURITY_HEADERS, ...headers], payload, contentType, knownContentLength);
  }

  /**
   * `HttpServletResponse#sendError`: the status is kept, the buffer is discarded and the error
   * page is never rendered, leaving an empty body.
   */
  sendError(status) {
    this.#write(status, SECURITY_HEADERS, null, null, false);
  }

  /**
   * A rejection by the container itself, before the filter chain — an invalid request target,
   * for instance. None of the application's headers have been written at that point.
   */
  sendContainerError(status, headers = []) {
    this.#write(status, headers, null, null, false);
  }

  #write(status, headers, body, contentType, knownContentLength) {
    if (this.#committed || this.#response.writableEnded || this.#response.destroyed) {
      return;
    }
    this.#committed = true;

    const head = [...headers];
    if (contentType !== null) {
      head.push(['Content-Type', contentType]);
    }

    const isHead = this.#request.method === 'HEAD';
    const bodyAllowed = status !== 204 && status !== 304;
    const payload = body ?? Buffer.alloc(0);
    if (bodyAllowed) {
      // The container sets `Content-Length` when the whole response fits in the response
      // buffer, or when the message converter announced the length itself; otherwise the
      // response is chunked.
      if (knownContentLength || payload.length <= RESPONSE_BUFFER_SIZE) {
        head.push(['Content-Length', String(payload.length)]);
      }
    }

    this.#applyKeepAlive(head);

    // The container writes a status line without a reason phrase.
    this.#response.writeHead(status, '', head.flat());
    this.#response.end(bodyAllowed && !isHead ? payload : undefined);
  }

  /**
   * The connector echoes `Connection: keep-alive` and advertises its timeout only when the
   * client asked for a persistent connection with that token; an HTTP/1.1 client that leaves
   * the header out gets neither, and the connection is persisted all the same.
   */
  #applyKeepAlive(head) {
    if (!this.#response.shouldKeepAlive || head.some(([name]) => name === 'Connection')) {
      return;
    }
    const tokens = (this.#request.headers.connection ?? '')
      .toLowerCase()
      .split(',')
      .map((token) => token.trim());
    if (tokens.includes('keep-alive')) {
      head.push(['Keep-Alive', `timeout=${KEEP_ALIVE_TIMEOUT_SECONDS}`]);
      head.push(['Connection', 'keep-alive']);
    } else {
      this.#response.removeHeader('Connection');
    }
  }
}
