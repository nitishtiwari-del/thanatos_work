// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// A port of the parts of the `property-expr` package the library uses: splitting a path into its
// parts, normalizing quoted parts, walking an object along a path and joining parts back.
package com.jquense.yup.util;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsNull;
import com.jquense.yup.js.JsObject;
import java.util.ArrayList;
import java.util.List;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/** The path expressions of the library, split into their parts and walked over values. */
public final class PropertyExpr {
  private PropertyExpr() {}

  private static final Pattern SPLIT = Pattern.compile("[^.^\\]^\\[]+|(?=\\[\\]|\\.\\.)");
  private static final Pattern DIGITS = Pattern.compile("^\\d+$");
  private static final Pattern CLEAN_QUOTES = Pattern.compile("^\\s*(['\"]?)(.*?)(\\1)\\s*$");
  private static final Pattern SPECIAL_CHARS =
      Pattern.compile("[~`!#$%\\^&*+=\\-\\[\\]\\\\';,/{}|\\\\\":<>\\?]");

  /** property-expr's split: every run of ordinary characters, and empty parts at "[]" and "..". */
  public static List<String> split(Object path) {
    // The runtime reads the path with String.prototype.match, which only a string has.
    if (!(path instanceof String string)) {
      if (path == null || path == JsNull.NULL) throw JsError.cannotRead(path, "match");
      throw JsError.notAFunction("path.match");
    }
    List<String> parts = new ArrayList<>();
    Matcher matcher = SPLIT.matcher(string);
    int index = 0;
    while (index <= string.length()) {
      if (matcher.find(index)) {
        parts.add(matcher.group());
        index = matcher.end();
        if (matcher.end() == matcher.start()) index++;
      } else {
        break;
      }
    }
    if (parts.isEmpty()) parts.add("");
    return parts;
  }

  /** property-expr's normalizePath: the parts of a path with their quotes stripped. */
  public static List<String> normalizePath(Object path) {
    List<String> parts = new ArrayList<>();
    for (String part : split(path)) {
      parts.add(CLEAN_QUOTES.matcher(part).replaceAll("$2"));
    }
    return parts;
  }

  /** property-expr's join: parts back into a path, digits and quoted parts in brackets. */
  public static String join(List<String> segments) {
    StringBuilder path = new StringBuilder();
    for (String part : segments) {
      if (isQuoted(part) || DIGITS.matcher(part).matches()) {
        path.append('[').append(part).append(']');
      } else {
        if (path.length() > 0) path.append('.');
        path.append(part);
      }
    }
    return path.toString();
  }

  /** property-expr's forEach over the raw parts of a path. */
  public static void forEach(String path, PartVisitor visitor) {
    forEach(split(path), visitor);
  }

  /** property-expr's forEach over parts already split. */
  public static void forEach(List<String> parts, PartVisitor visitor) {
    for (int index = 0; index < parts.size(); index++) {
      String part = parts.get(index);
      if (part.isEmpty()) continue;
      if (shouldBeQuoted(part)) part = '"' + part + '"';
      boolean isBracket = isQuoted(part);
      boolean isArray = !isBracket && DIGITS.matcher(part).matches();
      visitor.visit(part, isBracket, isArray, index, parts);
    }
  }

  /** The visitor of forEach: the raw part, whether it was bracketed, whether it was an index. */
  public interface PartVisitor {
    void visit(String part, boolean isBracket, boolean isArray, int index, List<String> parts);
  }

  /** property-expr's getter: reads the value along a path, safely or not. */
  public interface Getter {
    Object get(Object data);
  }

  /** A getter over a path, as the library builds them. */
  public static Getter getter(Object path, boolean safe) {
    List<String> parts = normalizePath(path);
    return data -> {
      Object current = data;
      for (String part : parts) {
        if (!Js.nullish(current) || !safe) {
          current = Js.get(current, part);
        } else {
          return null;
        }
      }
      return current;
    };
  }

  private static boolean isQuoted(String part) {
    return !part.isEmpty() && (part.charAt(0) == '\'' || part.charAt(0) == '"');
  }

  private static boolean shouldBeQuoted(String part) {
    if (isQuoted(part)) return false;
    if (SPECIAL_CHARS.matcher(part).find()) return true;
    return startsWithDigit(part) && !DIGITS.matcher(part).matches();
  }

  private static boolean startsWithDigit(String part) {
    return !part.isEmpty() && part.charAt(0) >= '0' && part.charAt(0) <= '9';
  }

  /** Object.keys of a value, as far as the library reaches it. */
  public static List<String> keys(Object value) {
    if (value instanceof JsObject o) return o.keys();
    if (value instanceof JsArray a) return a.keys();
    if (value instanceof String s) {
      List<String> keys = new ArrayList<>();
      for (int i = 0; i < s.length(); i++) keys.add(JsObject.keyOfIndex(i));
      keys.add("length");
      return keys;
    }
    return new ArrayList<>();
  }
}
