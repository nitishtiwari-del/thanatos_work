package io.spring.api.http;

import java.io.UnsupportedEncodingException;
import java.net.URLDecoder;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/** Splitting and decoding of the request target, the way the original's container did it. */
final class Paths {

  private Paths() {}

  /** The part of the target before '?', exactly as the client sent it. */
  static String rawPathOf(String target) {
    int query = target.indexOf('?');
    return query >= 0 ? target.substring(0, query) : target;
  }

  /** The raw query string without the leading '?', or null when there is none. */
  static String rawQueryOf(String target) {
    int query = target.indexOf('?');
    return query >= 0 ? target.substring(query + 1) : null;
  }

  /** Decodes the URI path: only '%xx' escapes are decoded, '+' stays as is. */
  static String decode(String rawPath) {
    if (rawPath.indexOf('%') < 0) {
      return rawPath;
    }
    StringBuilder decoded = new StringBuilder(rawPath.length());
    for (int i = 0; i < rawPath.length(); i++) {
      char c = rawPath.charAt(i);
      if (c == '%' && i + 2 < rawPath.length()) {
        int high = Character.digit(rawPath.charAt(i + 1), 16);
        int low = Character.digit(rawPath.charAt(i + 2), 16);
        if (high >= 0 && low >= 0) {
          decoded.append((char) ((high << 4) + low));
          i += 2;
          continue;
        }
      }
      decoded.append(c);
    }
    return decoded.toString();
  }

  static String pathOf(String target) {
    return decode(rawPathOf(target));
  }

  /**
   * Decodes the query string into parameters the way a servlet container does: names and values are
   * percent-decoded, '+' becomes a space and repeated names keep their order.
   */
  static Map<String, List<String>> queryParametersOf(String target) {
    Map<String, List<String>> parameters = new LinkedHashMap<>();
    String query = rawQueryOf(target);
    if (query == null || query.isEmpty()) {
      return parameters;
    }
    for (String pair : query.split("&")) {
      int equals = pair.indexOf('=');
      String name;
      String value;
      if (equals >= 0) {
        name = pair.substring(0, equals);
        value = pair.substring(equals + 1);
      } else {
        name = pair;
        value = "";
      }
      parameters.computeIfAbsent(formDecode(name), key -> new ArrayList<>()).add(formDecode(value));
    }
    return parameters;
  }

  private static String formDecode(String value) {
    try {
      return URLDecoder.decode(value, StandardCharsets.UTF_8.name());
    } catch (UnsupportedEncodingException e) {
      throw new IllegalStateException(e);
    }
  }
}
