/**
 * The framework-level failures the dispatcher can raise.
 *
 * None of them is handled individually: `GlobalExceptionHandlerController` declares an
 * `@ExceptionHandler(Exception.class)` catch-all, which takes precedence over Spring MVC's own
 * exception resolvers. That is why a request with an unsupported method, an unreadable body, an
 * unsupported or unacceptable media type, a missing request parameter or no handler at all is
 * reported as a 500 rather than as the 405/415/406/400/404 it would be without that handler.
 */

class WebException extends Error {
  constructor(message, name) {
    super(message);
    this.name = name;
  }
}

export class HttpRequestMethodNotSupportedError extends WebException {
  constructor(method) {
    super(`Request method '${method}' is not supported`, 'HttpRequestMethodNotSupportedException');
  }
}

export class HttpMediaTypeNotSupportedError extends WebException {
  constructor(message) {
    super(message, 'HttpMediaTypeNotSupportedException');
  }
}

export class HttpMediaTypeNotAcceptableError extends WebException {
  constructor(message) {
    super(message, 'HttpMediaTypeNotAcceptableException');
  }
}

export class HttpMessageNotReadableError extends WebException {
  constructor(message) {
    super(message, 'HttpMessageNotReadableException');
  }
}

export class MissingServletRequestParameterError extends WebException {
  constructor(name) {
    super(`Required request parameter '${name}' is not present`, 'MissingServletRequestParameterException');
  }
}

export class NoResourceFoundError extends WebException {
  constructor(path) {
    super(`No static resource ${path}`, 'NoResourceFoundException');
  }
}

/** Raised by `@Valid` binding; the only failure reported with its own status (400). */
export class MethodArgumentNotValidError extends WebException {
  constructor(field, message) {
    super(`${field}: ${message}`, 'MethodArgumentNotValidException');
    this.field = field;
  }
}

/** Raised by `@PreAuthorize` and by the access denied handler. */
export class AccessDeniedError extends WebException {
  constructor(message = 'Access Denied') {
    super(message, 'AccessDeniedException');
  }
}

/** `UserDetailsService` could not load the user; an authentication exception. */
export class UsernameNotFoundError extends WebException {
  constructor(username) {
    super(`User '${username}' not found`, 'UsernameNotFoundException');
  }
}

/** Authentication failed; `UserService#signin` turns it into a 422. */
export class BadCredentialsError extends WebException {
  constructor(message = 'Bad credentials') {
    super(message, 'BadCredentialsException');
  }
}
