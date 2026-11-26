package io.spring.api.http;

import io.micronaut.http.HttpStatus;
import io.micronaut.http.MutableHttpResponse;
import jakarta.inject.Singleton;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Locale;
import java.util.Set;

/**
 * The CORS handling of the original's configuration and processor: always adds the Vary headers,
 * answers pre-flights itself and rejects requests the configuration does not allow.
 */
@Singleton
public class Cors {

  private static final String[] ALLOWED_METHODS = {"HEAD", "GET", "POST", "PUT", "DELETE", "PATCH"};
  private static final String[] ALLOWED_HEADERS = {
    "Authorization", "Cache-Control", "Content-Type"
  };

  /** Adds the Vary headers the processor adds before it looks at anything. */
  static void addVary(MutableHttpResponse<?> response) {
    response.header("Vary", "Origin");
    response.header("Vary", "Access-Control-Request-Method");
    response.header("Vary", "Access-Control-Request-Headers");
  }

  /**
   * Processes the request the way the original's filter did. Returns the answer when the filter
   * stopped the request (pre-flight or rejection), null when the request continues.
   */
  MutableHttpResponse<?> process(ApiRequest request) {
    String origin = request.header("Origin");
    if (origin == null) {
      return null;
    }
    boolean preFlight =
        "OPTIONS".equals(request.getMethod())
            && request.header("Access-Control-Request-Method") != null;
    String method =
        preFlight ? request.header("Access-Control-Request-Method").trim() : request.getMethod();
    if (!isAllowedMethod(method)) {
      return invalid();
    }
    List<String> requestedHeaders = accessControlRequestHeaders(request);
    List<String> allowedHeaders = checkHeaders(requestedHeaders);
    if (allowedHeaders == null) {
      return invalid();
    }
    MutableHttpResponse<?> response;
    if (preFlight) {
      response = Responses.empty(HttpStatus.OK);
      response.header("Access-Control-Allow-Origin", "*");
      response.header("Access-Control-Allow-Methods", String.join(",", ALLOWED_METHODS));
      if (!allowedHeaders.isEmpty()) {
        response.header("Access-Control-Allow-Headers", String.join(", ", allowedHeaders));
      }
    } else {
      response = null;
    }
    return response;
  }

  /** Attaches the CORS headers a non pre-flight request carries into the pipeline. */
  static void attachOrigin(MutableHttpResponse<?> response) {
    response.header("Access-Control-Allow-Origin", "*");
  }

  /**
   * The rejection the original's CORS processor wrote straight to the response, without a content
   * type.
   */
  private MutableHttpResponse<?> invalid() {
    MutableHttpResponse<?> response =
        Responses.body(HttpStatus.FORBIDDEN, "Invalid CORS request".getBytes(), null);
    response.header(FirewallCustomizer.SUPPRESS_CONTENT_TYPE, "true");
    return response;
  }

  private boolean isAllowedMethod(String method) {
    for (String allowed : ALLOWED_METHODS) {
      if (allowed.equalsIgnoreCase(method)) {
        return true;
      }
    }
    return false;
  }

  private List<String> accessControlRequestHeaders(ApiRequest request) {
    String header = request.header("Access-Control-Request-Headers");
    if (header == null || header.isEmpty()) {
      return new ArrayList<>();
    }
    return new ArrayList<>(Arrays.asList(header.split(",")));
  }

  /** The requested headers that are allowed, or null when one of them is not. */
  private List<String> checkHeaders(List<String> requested) {
    List<String> allowed = new ArrayList<>();
    for (String name : requested) {
      String trimmed = name.trim();
      if (!isAllowedHeader(trimmed)) {
        return null;
      }
      allowed.add(trimmed);
    }
    return allowed;
  }

  private boolean isAllowedHeader(String name) {
    for (String allowed : ALLOWED_HEADERS) {
      if (allowed.equalsIgnoreCase(name)) {
        return true;
      }
    }
    return false;
  }

  /** The methods the OPTIONS handler may report, in the order the original reported them. */
  static String allowValue(List<String> mapped) {
    Set<String> values = new LinkedHashSet<>();
    for (String method : mapped) {
      values.add(method);
      if ("GET".equals(method)) {
        values.add("HEAD");
      }
    }
    values.add("OPTIONS");
    return String.join(",", values);
  }

  /** All methods except TRACE, what the original reported when no method is mapped at all. */
  static String allMethodsValue() {
    Set<String> values =
        new LinkedHashSet<>(Arrays.asList("GET", "HEAD", "POST", "PUT", "PATCH", "DELETE"));
    values.add("OPTIONS");
    return String.join(",", values);
  }

  /** The allowed methods in the order the original's 405 listed them. */
  static String methodNotAllowedValue(List<String> mapped) {
    String[] order = {"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "TRACE"};
    Set<String> mappedSet = new LinkedHashSet<>();
    for (String method : mapped) {
      mappedSet.add(method.toUpperCase(Locale.ROOT));
    }
    List<String> values = new ArrayList<>();
    for (String method : order) {
      if (mappedSet.contains(method)) {
        values.add(method);
      }
    }
    return String.join(",", values);
  }
}
