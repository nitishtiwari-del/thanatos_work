/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 *
 * A port of property-expr (MIT, Copyright (c) 2014 Jason Quense), which is itself based on Kendo UI
 * Core expression code.
 */
package org.yup.util;

import java.util.ArrayList;
import java.util.List;
import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSFunction;
import org.yup.js.JSRegExp;
import org.yup.js.JSUndefined;

/** Paths into values: {@code "a.b[0].c"}. */
public final class PropertyExpr {
  private static final JSRegExp SPLIT = JSRegExp.of("[^.^\\]^[]+|(?=\\[\\]|\\.\\.)", "g");
  private static final JSRegExp DIGIT = JSRegExp.of("^\\d+$", "");
  private static final JSRegExp LEAD_DIGIT = JSRegExp.of("^\\d", "");
  private static final JSRegExp SPECIAL_CHARS =
      JSRegExp.of("[~`!#$%\\^&*+=\\-\\[\\]\\\\';,/{}|\\\\\":<>\\?]", "g");
  private static final JSRegExp CLEAN_QUOTES = JSRegExp.of("^\\s*(['\"]?)(.*?)(\\1)\\s*$", "");

  private PropertyExpr() {}

  /** The parts of a path, as written. */
  public static List<String> split(String path) {
    JSArray matches = SPLIT.matchGlobal(path);
    if (matches == null) {
      List<String> single = new ArrayList<>();
      single.add("");
      return single;
    }
    List<String> parts = new ArrayList<>();
    for (Object match : matches.toList()) parts.add((String) match);
    return parts;
  }

  /** The parts of a path with their quotes removed. */
  public static List<String> normalizePath(String path) {
    List<String> parts = new ArrayList<>();
    for (String part : split(path)) {
      parts.add(CLEAN_QUOTES.replace(part,
          JSFunction.of("", (self, args) -> JSFunction.arg(args, 2))));
    }
    return parts;
  }

  /** Reads the value at a path; a safe getter stops at null and undefined. */
  public static Object getValue(String path, Object data, boolean safe) {
    Object current = data;
    for (String part : normalizePath(path)) {
      if (JS.nullish(current) && safe) return JSUndefined.VALUE;
      current = JS.get(current, part);
    }
    return current;
  }

  /** Joins path parts back into a path. */
  public static String join(List<String> segments) {
    StringBuilder path = new StringBuilder();
    for (String part : segments) {
      if (isQuoted(part) || DIGIT.test(part)) {
        path.append('[').append(part).append(']');
      } else {
        if (path.length() > 0) path.append('.');
        path.append(part);
      }
    }
    return path.toString();
  }

  /** What {@link #forEach} hands to its caller for each part of a path. */
  public interface PartVisitor {
    void visit(String part, boolean isBracket, boolean isArray, int index);
  }

  /** Walks the parts of a path, telling brackets and array indexes apart. */
  public static void forEach(String path, PartVisitor visitor) {
    List<String> parts = split(path);
    for (int index = 0; index < parts.size(); index++) {
      String part = parts.get(index);
      if (part.isEmpty()) continue;
      if (shouldBeQuoted(part)) part = "\"" + part + "\"";
      boolean isBracket = isQuoted(part);
      boolean isArray = !isBracket && DIGIT.test(part);
      visitor.visit(part, isBracket, isArray, index);
    }
  }

  private static boolean isQuoted(String text) {
    return !text.isEmpty() && (text.charAt(0) == '\'' || text.charAt(0) == '"');
  }

  private static boolean hasLeadingNumber(String part) {
    return LEAD_DIGIT.find(part, 0) != null && DIGIT.find(part, 0) == null;
  }

  private static boolean hasSpecialChars(String part) {
    return SPECIAL_CHARS.test(part);
  }

  private static boolean shouldBeQuoted(String part) {
    return !isQuoted(part) && (hasLeadingNumber(part) || hasSpecialChars(part));
  }
}
