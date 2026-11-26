package io.spring.api.http;

import io.micronaut.http.HttpRequest;
import io.micronaut.http.server.netty.NettyHttpRequest;
import io.spring.core.user.User;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * The request as the API pipeline sees it: the target, the path and query parameters the way the
 * original's container decoded them, the headers, the body and the current user.
 */
public class ApiRequest {

  private final HttpRequest<?> request;
  private final String target;
  private final String path;
  private final Map<String, List<String>> queryParameters;
  private final byte[] body;
  private final BodyReader bodyReader;
  private final Map<String, List<String>> pathVariables = new LinkedHashMap<>();

  private User user;

  public ApiRequest(HttpRequest<?> request, byte[] body, BodyReader bodyReader) {
    this.request = request;
    this.target = ((NettyHttpRequest<?>) request).getNativeRequest().uri();
    this.body = body;
    this.bodyReader = bodyReader;
    this.path = Paths.pathOf(target);
    this.queryParameters = Paths.queryParametersOf(target);
  }

  /** Reads and validates the JSON request body into the given parameter type. */
  public <T> T bind(Class<T> type) {
    return bodyReader.bind(this, type);
  }

  public HttpRequest<?> nativeRequest() {
    return request;
  }

  public String getMethod() {
    return request.getMethodName();
  }

  /** The request target exactly as the client sent it. */
  public String getTarget() {
    return target;
  }

  /** The raw, undecoded path — what the original showed in its error document. */
  public String getRawPath() {
    return Paths.rawPathOf(target);
  }

  public String getPath() {
    return path;
  }

  public byte[] getBody() {
    return body;
  }

  public String getBodyText() {
    return new String(body, StandardCharsets.UTF_8);
  }

  /** The first value of a query parameter, or null when absent. */
  public String parameter(String name) {
    List<String> values = queryParameters.get(name);
    return values == null || values.isEmpty() ? null : values.get(0);
  }

  /**
   * A query parameter the original read as an int with a default: its type conversion removed every
   * whitespace character before it read the number, and its number reader understood the radix
   * prefixes of decode. A value that still is not a number failed the conversion, which answered
   * 400.
   */
  public int intParameter(String name, int defaultValue) {
    String value = parameter(name);
    if (value == null || value.isEmpty()) {
      return defaultValue;
    }
    String trimmed = trimAllWhitespace(value);
    try {
      return isHexNumber(trimmed) ? Integer.decode(trimmed) : Integer.valueOf(trimmed);
    } catch (NumberFormatException e) {
      throw ApiException.badRequest();
    }
  }

  private static String trimAllWhitespace(String value) {
    StringBuilder result = new StringBuilder(value.length());
    for (int i = 0; i < value.length(); i++) {
      if (!Character.isWhitespace(value.charAt(i))) {
        result.append(value.charAt(i));
      }
    }
    return result.toString();
  }

  /** True for the prefixes the original's number reader decoded as radix 16. */
  private static boolean isHexNumber(String value) {
    int index = value.startsWith("-") ? 1 : 0;
    return value.startsWith("0x", index)
        || value.startsWith("0X", index)
        || value.startsWith("#", index);
  }

  public String header(String name) {
    return request.getHeaders().get(name);
  }

  public String pathVariable(String name) {
    return pathVariables.get(name).get(0);
  }

  void pathVariable(String name, String value) {
    pathVariables.computeIfAbsent(name, key -> new ArrayList<>()).add(value);
  }

  public User getUser() {
    return user;
  }

  public void setUser(User user) {
    this.user = user;
  }
}
