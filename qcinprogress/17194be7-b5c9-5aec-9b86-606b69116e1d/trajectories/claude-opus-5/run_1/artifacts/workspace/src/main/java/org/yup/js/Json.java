/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js;

import java.math.BigInteger;
import java.util.ArrayList;
import java.util.IdentityHashMap;
import java.util.List;

/** {@code JSON.parse} and {@code JSON.stringify}, with the syntax errors the engine reports. */
public final class Json {
  private final String source;
  private int position;

  private Json(String source) {
    this.source = source;
  }

  /** {@code JSON.parse(text)}. */
  public static Object parse(String text) {
    Json parser = new Json(text);
    parser.skipWhitespace();
    Object value = parser.parseValue();
    parser.skipWhitespace();
    if (parser.position < text.length()) {
      throw parser.at("Unexpected non-whitespace character after JSON", parser.position);
    }
    return value;
  }

  // -------------------------------------------------------------------------------------------
  // Parsing

  private boolean end() {
    return position >= source.length();
  }

  private char peek() {
    return source.charAt(position);
  }

  private void skipWhitespace() {
    while (!end()) {
      char c = peek();
      if (c != ' ' && c != '\t' && c != '\n' && c != '\r') break;
      position++;
    }
  }

  private Object parseValue() {
    if (end()) throw endOfInput();
    char c = peek();
    switch (c) {
      case '{':
        return parseObject();
      case '[':
        return parseArray();
      case '"':
        return parseString();
      case 't':
        expectLiteral("true");
        return Boolean.TRUE;
      case 'f':
        expectLiteral("false");
        return Boolean.FALSE;
      case 'n':
        expectLiteral("null");
        return null;
      default:
        if (c == '-' || (c >= '0' && c <= '9')) return parseNumber();
        throw unexpectedToken(position);
    }
  }

  private void expectLiteral(String word) {
    for (int i = 0; i < word.length(); i++) {
      int index = position + i;
      if (index >= source.length()) throw endOfInput();
      if (source.charAt(index) != word.charAt(i)) throw unexpectedToken(index);
    }
    position += word.length();
  }

  private JSObject parseObject() {
    position++;
    JSObject out = new JSObject();
    skipWhitespace();
    if (!end() && peek() == '}') {
      position++;
      return out;
    }
    boolean first = true;
    while (true) {
      skipWhitespace();
      if (end() || peek() != '"') {
        String message = first ? "Expected property name or '}'"
            : "Expected double-quoted property name";
        throw positional(message, position);
      }
      String key = parseString();
      skipWhitespace();
      if (end() || peek() != ':') {
        throw positional("Expected ':' after property name", position);
      }
      position++;
      skipWhitespace();
      out.put(key, parseValue());
      skipWhitespace();
      if (!end() && peek() == ',') {
        position++;
        first = false;
        continue;
      }
      if (!end() && peek() == '}') {
        position++;
        return out;
      }
      throw positional("Expected ',' or '}' after property value", position);
    }
  }

  private JSArray parseArray() {
    position++;
    JSArray out = new JSArray();
    skipWhitespace();
    if (!end() && peek() == ']') {
      position++;
      return out;
    }
    while (true) {
      skipWhitespace();
      out.push(parseValue());
      skipWhitespace();
      if (!end() && peek() == ',') {
        position++;
        continue;
      }
      if (!end() && peek() == ']') {
        position++;
        return out;
      }
      throw positional("Expected ',' or ']' after array element", position);
    }
  }

  private String parseString() {
    position++;
    StringBuilder out = new StringBuilder();
    while (true) {
      if (end()) throw positional("Unterminated string", position);
      char c = peek();
      if (c == '"') {
        position++;
        return out.toString();
      }
      if (c < 0x20) throw positional("Bad control character in string literal", position);
      if (c != '\\') {
        out.append(c);
        position++;
        continue;
      }
      position++;
      if (end()) throw positional("Unterminated string", position);
      char escape = peek();
      switch (escape) {
        case '"':
        case '\\':
        case '/':
          out.append(escape);
          position++;
          break;
        case 'b':
          out.append('\b');
          position++;
          break;
        case 'f':
          out.append('\f');
          position++;
          break;
        case 'n':
          out.append('\n');
          position++;
          break;
        case 'r':
          out.append('\r');
          position++;
          break;
        case 't':
          out.append('\t');
          position++;
          break;
        case 'u': {
          int value = 0;
          for (int i = 1; i <= 4; i++) {
            int index = position + i;
            int digit = index < source.length()
                ? Character.digit(source.charAt(index), 16) : -1;
            if (digit < 0) throw positional("Bad Unicode escape", Math.min(index, source.length()));
            value = value * 16 + digit;
          }
          out.append((char) value);
          position += 5;
          break;
        }
        default:
          throw positional("Bad escaped character", position);
      }
    }
  }

  private Double parseNumber() {
    int start = position;
    if (peek() == '-') {
      position++;
      if (end() || !isDigit(peek())) throw positional("No number after minus sign", position);
    }
    if (peek() == '0') {
      position++;
    } else {
      while (!end() && isDigit(peek())) position++;
    }
    if (!end() && peek() == '.') {
      position++;
      if (end() || !isDigit(peek())) {
        throw positional("Unterminated fractional number", position);
      }
      while (!end() && isDigit(peek())) position++;
    }
    if (!end() && (peek() == 'e' || peek() == 'E')) {
      position++;
      if (!end() && (peek() == '+' || peek() == '-')) position++;
      if (end() || !isDigit(peek())) {
        throw positional("Exponent part is missing a number", position);
      }
      while (!end() && isDigit(peek())) position++;
    }
    if (!end() && isDigit(peek())) throw positional("Unexpected number", position);
    return Double.parseDouble(source.substring(start, position));
  }

  private static boolean isDigit(char c) {
    return c >= '0' && c <= '9';
  }

  // -------------------------------------------------------------------------------------------
  // Syntax errors

  private JSError endOfInput() {
    return JSError.syntaxError("Unexpected end of JSON input");
  }

  private JSError positional(String message, int at) {
    return at(message + " in JSON", at);
  }

  private JSError at(String message, int at) {
    return JSError.syntaxError(message + " at position " + at + lineColumn(at));
  }

  private String lineColumn(int at) {
    int line = 1;
    int lastBreak = -1;
    for (int i = 0; i < at && i < source.length(); i++) {
      if (source.charAt(i) == '\n') {
        line++;
        lastBreak = i;
      }
    }
    return " (line " + line + " column " + (at - lastBreak) + ")";
  }

  private JSError unexpectedToken(int at) {
    if (source.equals("undefined") || source.equals("NaN") || source.equals("Infinity")
        || source.equals("[object Object]")) {
      return JSError.syntaxError("\"" + source + "\" is not valid JSON");
    }
    String context;
    if (source.length() <= 20) {
      context = "\"" + source + "\"";
    } else {
      int from = Math.max(0, at - 10);
      int to = Math.min(source.length(), at + 10);
      context = (from > 0 ? "..." : "") + "\"" + source.substring(from, to) + "\""
          + (to < source.length() ? "..." : "");
    }
    return JSError.syntaxError(
        "Unexpected token '" + source.charAt(at) + "', " + context + " is not valid JSON");
  }

  // -------------------------------------------------------------------------------------------
  // Stringifying

  /** {@code JSON.stringify(value)}; null when the result is {@code undefined}. */
  public static String stringify(Object value) {
    return stringify(value, null, 0);
  }

  /** {@code JSON.stringify(value, replacer, space)}. */
  public static String stringify(Object value, JSFunction replacer, int indent) {
    Writer writer = new Writer(replacer, indent);
    JSObject holder = new JSObject();
    holder.put("", value);
    return writer.property(holder, "", value, "");
  }

  private static final class Writer {
    private final JSFunction replacer;
    private final int indent;
    private final IdentityHashMap<Object, Boolean> stack = new IdentityHashMap<>();

    Writer(JSFunction replacer, int indent) {
      this.replacer = replacer;
      this.indent = indent;
    }

    /** {@code SerializeJSONProperty}. */
    String property(Object holder, String key, Object raw, String gap) {
      Object value = raw;
      if (value instanceof JSDate) {
        JSDate date = (JSDate) value;
        value = date.isValid() ? date.toISOString() : null;
      }
      if (replacer != null) value = replacer.call(holder, key, value);
      return serialize(value, gap);
    }

    private String serialize(Object value, String gap) {
      if (value == null) return "null";
      if (value == JSUndefined.VALUE) return null;
      if (value instanceof Boolean) return value.toString();
      if (value instanceof String) return quote((String) value);
      if (value instanceof Double) {
        double number = (Double) value;
        return Double.isNaN(number) || Double.isInfinite(number) ? "null"
            : JSNumber.toString(number);
      }
      if (value instanceof BigInteger) {
        throw JSError.typeError("Do not know how to serialize a BigInt");
      }
      if (value instanceof JSSymbol || value instanceof JSFunction) return null;
      if (value instanceof JSArray) return array((JSArray) value, gap);
      return object(value, gap);
    }

    private String array(JSArray value, String gap) {
      enter(value);
      String inner = gap + " ".repeat(indent);
      List<String> parts = new ArrayList<>();
      for (int i = 0; i < value.length(); i++) {
        String part = property(value, String.valueOf(i), value.get(i), inner);
        parts.add(part == null ? "null" : part);
      }
      leave(value);
      return wrap(parts, "[", "]", gap, inner);
    }

    private String object(Object value, String gap) {
      enter(value);
      String inner = gap + " ".repeat(indent);
      List<String> parts = new ArrayList<>();
      for (String key : JS.keys(value)) {
        String part = property(value, key, JS.get(value, key), inner);
        if (part != null) parts.add(quote(key) + (indent > 0 ? ": " : ":") + part);
      }
      leave(value);
      return wrap(parts, "{", "}", gap, inner);
    }

    private String wrap(List<String> parts, String open, String close, String gap, String inner) {
      if (parts.isEmpty()) return open + close;
      if (indent == 0) return open + String.join(",", parts) + close;
      return open + "\n" + inner + String.join(",\n" + inner, parts) + "\n" + gap + close;
    }

    private void enter(Object value) {
      if (stack.put(value, Boolean.TRUE) != null) {
        throw JSError.typeError("Converting circular structure to JSON");
      }
    }

    private void leave(Object value) {
      stack.remove(value);
    }
  }

  /** The six-character escape of a code unit, in lower case hexadecimal. */
  private static String unicodeEscape(char c) {
    String hex = Integer.toHexString(c);
    return "\\u" + "0".repeat(4 - hex.length()) + hex;
  }

  /** {@code QuoteJSONString}: the JSON form of a string, with lone surrogates escaped. */
  public static String quote(String text) {
    StringBuilder out = new StringBuilder(text.length() + 2);
    out.append('"');
    for (int i = 0; i < text.length(); i++) {
      char c = text.charAt(i);
      switch (c) {
        case '"':
          out.append("\\\"");
          break;
        case '\\':
          out.append("\\\\");
          break;
        case '\b':
          out.append("\\b");
          break;
        case '\f':
          out.append("\\f");
          break;
        case '\n':
          out.append("\\n");
          break;
        case '\r':
          out.append("\\r");
          break;
        case '\t':
          out.append("\\t");
          break;
        default:
          if (c < 0x20) {
            out.append(unicodeEscape(c));
          } else if (Character.isHighSurrogate(c)) {
            if (i + 1 < text.length() && Character.isLowSurrogate(text.charAt(i + 1))) {
              out.append(c).append(text.charAt(i + 1));
              i++;
            } else {
              out.append(unicodeEscape(c));
            }
          } else if (Character.isLowSurrogate(c)) {
            out.append(unicodeEscape(c));
          } else {
            out.append(c);
          }
          break;
      }
    }
    return out.append('"').toString();
  }
}
