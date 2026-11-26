package io.spring.api.http;

import java.util.ArrayList;
import java.util.List;

/**
 * The request mappings of the original's controllers. Patterns are matched the way the original's
 * path patterns matched: segment by segment, a single trailing segment variable, no trailing slash,
 * and HEAD requests reach the GET mappings.
 */
final class Router {

  /**
   * One mapping: the pattern with its variables, the HTTP methods it accepts, and whether it reads
   * a JSON request body.
   */
  static final class Mapping {
    final String pattern;
    final List<String> methods;
    final boolean consumesJson;

    Mapping(String pattern, List<String> methods, boolean consumesJson) {
      this.pattern = pattern;
      this.methods = methods;
      this.consumesJson = consumesJson;
    }
  }

  private final List<Mapping> mappings = new ArrayList<>();

  void add(String pattern, boolean consumesJson, String... methods) {
    mappings.add(new Mapping(pattern, List.of(methods), consumesJson));
  }

  /** The mappings whose pattern matches the request path, most specific pattern first. */
  List<Mapping> matchPattern(String path) {
    List<Mapping> matches = new ArrayList<>();
    for (Mapping mapping : mappings) {
      if (matchesPattern(mapping.pattern, path)) {
        matches.add(mapping);
      }
    }
    matches.sort(Router::compareSpecificity);
    return matches;
  }

  /**
   * The specificity order the original's pattern comparator gave: a pattern with more literal
   * segments wins over one with variables, as '/articles/feed' did over '/articles/{slug}'.
   */
  static int compareSpecificity(Mapping left, Mapping right) {
    int literals = Integer.compare(literalSegments(left.pattern), literalSegments(right.pattern));
    if (literals != 0) {
      return -literals;
    }
    int length = Integer.compare(left.pattern.length(), right.pattern.length());
    if (length != 0) {
      return -length;
    }
    return left.pattern.compareTo(right.pattern);
  }

  private static int literalSegments(String pattern) {
    int literals = 0;
    for (String segment : segments(pattern)) {
      if (!segment.startsWith("{")) {
        literals++;
      }
    }
    return literals;
  }

  /** True when one of the mappings that match the path accepts the method. */
  static boolean acceptsMethod(List<Mapping> matches, String method) {
    for (Mapping mapping : matches) {
      for (String candidate : mapping.methods) {
        if (candidate.equals(method)) {
          return true;
        }
      }
    }
    return false;
  }

  static List<String> allowedMethods(List<Mapping> matches) {
    List<String> allowed = new ArrayList<>();
    for (Mapping mapping : matches) {
      for (String method : mapping.methods) {
        if (!allowed.contains(method)) {
          allowed.add(method);
        }
      }
    }
    return allowed;
  }

  /** The number of path segments of the pattern, for matching paths against it. */
  static boolean matchesPattern(String pattern, String path) {
    String[] patternSegments = segments(pattern);
    String[] pathSegments = segments(path);
    if (patternSegments.length != pathSegments.length) {
      return false;
    }
    for (int i = 0; i < patternSegments.length; i++) {
      String patternSegment = patternSegments[i];
      if (patternSegment.startsWith("{") && patternSegment.endsWith("}")) {
        continue;
      }
      if (!patternSegment.equals(pathSegments[i])) {
        return false;
      }
    }
    return true;
  }

  private static String[] segments(String value) {
    if (value.isEmpty()) {
      return new String[0];
    }
    return value.substring(1).split("/");
  }

  /** The pattern variables of the path, keyed by the pattern's names. */
  static void bind(ApiRequest request, Mapping mapping) {
    String[] patternSegments = segments(mapping.pattern);
    String[] pathSegments = segments(request.getPath());
    for (int i = 0; i < patternSegments.length; i++) {
      String patternSegment = patternSegments[i];
      if (patternSegment.startsWith("{") && patternSegment.endsWith("}")) {
        request.pathVariable(
            patternSegment.substring(1, patternSegment.length() - 1), pathSegments[i]);
      }
    }
  }
}
