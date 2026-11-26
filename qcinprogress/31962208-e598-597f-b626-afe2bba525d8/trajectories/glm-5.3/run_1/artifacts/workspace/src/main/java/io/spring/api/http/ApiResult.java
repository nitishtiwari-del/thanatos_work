package io.spring.api.http;

/** What a controller hands back: a status, a body to serialize and optional headers. */
public final class ApiResult {

  private final int status;
  private final Object body;
  private final byte[] rawBody;
  private final String rawContentType;
  private final java.util.Map<String, String> headers;

  private ApiResult(
      int status,
      Object body,
      byte[] rawBody,
      String rawContentType,
      java.util.Map<String, String> headers) {
    this.status = status;
    this.body = body;
    this.rawBody = rawBody;
    this.rawContentType = rawContentType;
    this.headers = headers;
  }

  public static ApiResult ok(Object body) {
    return new ApiResult(200, body, null, null, null);
  }

  public static ApiResult created(Object body) {
    return new ApiResult(201, body, null, null, null);
  }

  public static ApiResult noContent() {
    return new ApiResult(204, null, null, null, null);
  }

  /** A response whose body is the bytes the original wrote, with the content type it used. */
  public static ApiResult raw(int status, byte[] body, String contentType) {
    return new ApiResult(status, null, body, contentType, null);
  }

  public ApiResult header(String name, String value) {
    java.util.Map<String, String> withHeader =
        headers == null ? new java.util.LinkedHashMap<>() : new java.util.LinkedHashMap<>(headers);
    withHeader.put(name, value);
    return new ApiResult(status, body, rawBody, rawContentType, withHeader);
  }

  int status() {
    return status;
  }

  Object body() {
    return body;
  }

  byte[] rawBody() {
    return rawBody;
  }

  String rawContentType() {
    return rawContentType;
  }

  java.util.Map<String, String> headers() {
    return headers == null ? java.util.Map.of() : headers;
  }
}
