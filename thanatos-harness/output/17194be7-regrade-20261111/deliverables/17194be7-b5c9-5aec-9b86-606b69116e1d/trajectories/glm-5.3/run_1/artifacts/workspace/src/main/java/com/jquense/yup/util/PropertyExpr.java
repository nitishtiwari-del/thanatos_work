// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from property-expr (https://github.com/thepotatogroup/property-expr), which is based on Kendo UI Core
// expression code (https://github.com/telerik/kendo-ui-core): the splitting of property paths, the getters and
// setters they compile to, and the iteration of a path's parts.
package com.jquense.yup.util;

import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Undefined;
import java.util.ArrayList;
import java.util.List;
import com.jquense.yup.js.Js;
import java.util.function.BiConsumer;
import java.util.function.Function;

/** The property-expr path operations the library uses: split, normalizePath, getter, setter, join and forEach. */
public final class PropertyExpr {
  private PropertyExpr() {}

  /**
   * The split of a path into parts, as property-expr's {@code [^.^[\]]+|(?=\[\]|\.\.)} match produces them: the
   * runs between the separators, plus the empty matches the lookahead yields at {@code []} and {@code ..}. An
   * empty path splits to the single part {@code ['']}. The split reads {@code match} off the path, so a value
   * that is not a string fails as that read does.
   */
  public static List<String> split(Object path) {
    String text = asPathString(path);
    List<String> parts = new ArrayList<>();
    int i = 0;
    int n = text.length();
    while (i < n) {
      char c = text.charAt(i);
      if (c == '.' || c == '^' || c == '[' || c == ']') {
        if (text.startsWith("[]", i) || text.startsWith("..", i)) {
          parts.add("");
        }
        i++;
        continue;
      }
      int start = i;
      while (i < n && !isSeparator(text.charAt(i))) {
        i++;
      }
      parts.add(text.substring(start, i));
    }
    return parts.isEmpty() ? List.of("") : parts;
  }

  /**
   * The string a path is, with the runtime's failure for the values that are not one: property-expr calls
   * {@code path.match}, which reads {@code match} off the path and then calls it, and only strings have it.
   */
  private static String asPathString(Object path) {
    if (path == null || path == Undefined.VALUE) {
      throw new JsThrow(new JsError("TypeError", "Cannot read properties of "
          + (path == null ? "null" : "undefined") + " (reading 'match')"));
    }
    if (!(path instanceof String text)) {
      throw JsThrow.notAFunction("path.match");
    }
    return text;
  }

  private static boolean isSeparator(char c) {
    return c == '.' || c == '^' || c == '[' || c == ']';
  }

  /** True when the part is quoted, as property-expr understands quotation. */
  private static boolean isQuoted(String part) {
    return !part.isEmpty() && (part.charAt(0) == '\'' || part.charAt(0) == '"');
  }

  private static boolean isDigits(String part) {
    if (part.isEmpty()) {
      return false;
    }
    for (int i = 0; i < part.length(); i++) {
      char c = part.charAt(i);
      if (c < '0' || c > '9') {
        return false;
      }
    }
    return true;
  }

  private static boolean hasLeadingNumber(String part) {
    return !part.isEmpty() && part.charAt(0) >= '0' && part.charAt(0) <= '9' && !isDigits(part);
  }

  /**
   * property-expr's special-character test, whose regular expression carries the {@code g} flag: {@code test}
   * continues from the last match, so the result depends on the tests before it, exactly as the original's does.
   */
  private static int specialCharIndex = 0;

  private static boolean hasSpecialChars(String part) {
    for (int i = specialCharIndex; i < part.length(); i++) {
      if (isSpecialChar(part.charAt(i))) {
        specialCharIndex = i + 1;
        return true;
      }
    }
    specialCharIndex = 0;
    return false;
  }

  private static boolean isSpecialChar(char c) {
    switch (c) {
      case '~': case '`': case '!': case '#': case '$': case '%': case '^': case '&': case '*':
      case '+': case '=': case '-': case '[': case ']': case '\\': case '\'': case ';':
      case ',': case '/': case '{': case '}': case '|': case '"': case ':': case '<': case '>': case '?':
        return true;
      default:
        return false;
    }
  }

  private static boolean shouldBeQuoted(String part) {
    return !isQuoted(part) && (hasLeadingNumber(part) || hasSpecialChars(part));
  }

  /**
   * The quotes property-expr cleans a part with, its {@code /^\s*(['"]?)(.*?)(\1)\s*$/} match: the shortest
   * text between a pair of matching quotes, otherwise the part trimmed.
   */
  private static String cleanQuotes(String part) {
    int start = 0;
    int end = part.length();
    while (start < end && isPathSpace(part.charAt(start))) {
      start++;
    }
    if (start < end && (part.charAt(start) == '\'' || part.charAt(start) == '"')) {
      char quote = part.charAt(start);
      for (int close = start + 1; close < end; close++) {
        if (part.charAt(close) == quote && trailingSpaces(part, close + 1)) {
          return part.substring(start + 1, close);
        }
      }
    }
    int last = end;
    while (last > start && isPathSpace(part.charAt(last - 1))) {
      last--;
    }
    return part.substring(start, last);
  }

  private static boolean trailingSpaces(String part, int from) {
    for (int i = from; i < part.length(); i++) {
      if (!isPathSpace(part.charAt(i))) {
        return false;
      }
    }
    return true;
  }

  private static boolean isPathSpace(char c) {
    return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\u000b' || c == '\f';
  }

  /** normalizePath: the split parts with their quotes cleaned. */
  public static List<String> normalizePath(Object path) {
    List<String> out = new ArrayList<>();
    for (String part : split(path)) {
      out.add(cleanQuotes(part));
    }
    return out;
  }

  /**
   * The iteration of a path's parts, as property-expr's forEach yields them: quoted parts stay quoted, parts
   * that should be quoted become quoted, and each callback receives the part, whether it is bracketed, whether
   * it is an array index, its position and all the parts. The paths the library iterates are strings; an array
   * of parts, property-expr's other form, never reaches the library.
   */
  public static void forEach(String path, BiConsumer<Part, List<String>> callback) {
    List<String> parts = split(path);
    for (int i = 0; i < parts.size(); i++) {
      String part = parts.get(i);
      if (part.isEmpty()) {
        continue;
      }
      if (shouldBeQuoted(part)) {
        part = '"' + part + '"';
      }
      boolean isBracket = isQuoted(part);
      boolean isArray = !isBracket && isDigits(part);
      callback.accept(new Part(part, isBracket, isArray, i), parts);
    }
  }

  /** One part of a path as forEach reports it. */
  public record Part(String part, boolean isBracket, boolean isArray, int index) {}

  /** The joined path of normalized segments, as property-expr's join writes it. */
  public static String join(List<String> segments) {
    StringBuilder path = new StringBuilder();
    for (String part : segments) {
      if (isQuoted(part) || isDigits(part)) {
        path.append('[').append(part).append(']');
      } else {
        if (path.length() > 0) {
          path.append('.');
        }
        path.append(part);
      }
    }
    return path.toString();
  }

  /**
   * The getter of a path: reading each part in turn, and returning undefined where a safe getter cannot read on.
   */
  public static Function<Object, Object> getter(Object path) {
    List<String> parts = normalizePath(path);
    return data -> {
      Object current = data;
      for (String part : parts) {
        current = Js.getMember(current, part);
      }
      return current;
    };
  }

  /** The safe getter of a path: reading stops at null or undefined instead of throwing. */
  public static Function<Object, Object> safeGetter(Object path) {
    List<String> parts = normalizePath(path);
    return data -> {
      Object current = data;
      for (String part : parts) {
        if (current == null || current == Undefined.VALUE) {
          return Undefined.VALUE;
        }
        current = Js.getMember(current, part);
      }
      return current;
    };
  }

  /** The setter of a path: it writes the last part of a normalized path onto the value of the rest. */
  public static BiConsumer<Object, Object> setter(Object path) {
    List<String> parts = normalizePath(path);
    return (data, value) -> {
      if (parts.isEmpty()) {
        return;
      }
      Object current = data;
      for (int i = 0; i < parts.size() - 1; i++) {
        String part = parts.get(i);
        if (part.equals("__proto__") || part.equals("constructor") || part.equals("prototype")) {
          return;
        }
        current = Js.getMember(current, part);
      }
      com.jquense.yup.js.Js.setMember(current, parts.get(parts.size() - 1), value);
    };
  }
}
