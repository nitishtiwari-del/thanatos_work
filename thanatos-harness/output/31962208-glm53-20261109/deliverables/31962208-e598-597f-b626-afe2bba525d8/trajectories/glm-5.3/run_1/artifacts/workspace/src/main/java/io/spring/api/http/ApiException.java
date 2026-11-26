package io.spring.api.http;

import java.util.LinkedHashMap;
import java.util.Map;

/**
 * An answer the pipeline must give, thrown where the original's framework produced it: bound bodies
 * that cannot be read, unsupported media types, methods that are not mapped, requests that are not
 * acceptable and parameters that do not validate. The dispatcher turns these into responses, the
 * one place where exceptions become HTTP answers.
 */
public class ApiException extends RuntimeException {

  private final int status;
  private final Object body;
  private final Map<String, String> headers;
  private final boolean errorPage;

  private ApiException(int status, Object body, Map<String, String> headers, boolean errorPage) {
    super(status + (body == null ? "" : " " + body));
    this.status = status;
    this.body = body;
    this.headers = headers;
    this.errorPage = errorPage;
  }

  static ApiException unprocessable(io.spring.api.exception.ErrorResource body) {
    return new ApiException(422, body, null, false);
  }

  static ApiException unprocessableMessage(String message) {
    return new ApiException(422, Map.of("message", message), null, false);
  }

  static ApiException badRequest() {
    return new ApiException(400, null, null, false);
  }

  static ApiException notFound() {
    return new ApiException(404, null, null, true);
  }

  static ApiException forbidden() {
    return new ApiException(403, null, null, true);
  }

  /** The answer for a request to /error that has no error to describe. */
  static ApiException directError() {
    return new ApiException(999, null, null, false) {
      @Override
      boolean errorPage() {
        return false;
      }
    };
  }

  static ApiException methodNotAllowed(String allow) {
    return new ApiException(405, null, Map.of("Allow", allow), false);
  }

  static ApiException notAcceptable() {
    return new ApiException(406, null, null, false);
  }

  static ApiException unsupportedMediaType(String accept) {
    return new ApiException(415, null, accept == null ? Map.of() : Map.of("Accept", accept), false);
  }

  static ApiException serverError() {
    return new ApiException(500, null, null, true);
  }

  /** The status the original answered with. */
  int status() {
    return status;
  }

  /** The body the original answered with, if it had one. */
  Object body() {
    return body;
  }

  /** Headers the original set on the answer, in order. */
  Map<String, String> headers() {
    return headers == null ? Map.of() : headers;
  }

  /** True when the original answered through its error page instead of a plain answer. */
  boolean errorPage() {
    return errorPage;
  }

  static ApiException withHeaders(ApiException cause, Map<String, String> extra) {
    Map<String, String> headers = new LinkedHashMap<>(cause.headers());
    headers.putAll(extra);
    return new ApiException(cause.status, cause.body, headers, cause.errorPage);
  }
}
