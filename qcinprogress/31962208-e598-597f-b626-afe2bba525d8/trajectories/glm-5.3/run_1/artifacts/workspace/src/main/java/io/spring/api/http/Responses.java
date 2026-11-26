package io.spring.api.http;

import io.micronaut.http.HttpResponse;
import io.micronaut.http.HttpStatus;
import io.micronaut.http.MutableHttpResponse;

/** Helpers for building the exact responses the original produced. */
final class Responses {

  private Responses() {}

  /** A response with a body and content type, as the original's converters wrote it. */
  static MutableHttpResponse<?> body(HttpStatus status, byte[] body, String contentType) {
    MutableHttpResponse<?> response = HttpResponse.status(status);
    response.body(body);
    if (contentType != null) {
      response.contentType(contentType);
    }
    return response;
  }

  /** A response without a body or content type, the original's empty error answers. */
  static MutableHttpResponse<?> empty(HttpStatus status) {
    return HttpResponse.status(status);
  }

  static MutableHttpResponse<?> header(MutableHttpResponse<?> response, String name, String value) {
    response.header(name, value);
    return response;
  }
}
