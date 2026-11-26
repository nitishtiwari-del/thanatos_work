// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.util.List;
import java.util.function.BiFunction;

/**
 * JSON as V8 parses and prints it: {@code JSON.parse} with the runtime's SyntaxError messages and lone
 * surrogates kept, and {@code JSON.stringify} with the library's number printing, property order and
 * an optional replacer function.
 */
public final class Json {
  private Json() {}

  /** The SyntaxError JSON.parse throws, with V8's message. */
  private static RuntimeException syntaxError(String message) {
    return JsThrow.syntaxError(message);
  }

  private static final String EXPECTED_PROPERTY_NAME = "Expected property name or '}'";
  private static final String EXPECTED_COLON = "Expected ':' after property name";
  private static final String EXPECTED_COMMA_BRACE = "Expected ',' or '}' after property value";
  private static final String EXPECTED_QUOTED_NAME = "Expected double-quoted property name";
  private static final String EXPECTED_COMMA_BRACKET = "Expected ',' or ']' after array element";
  private static final String UNEXPECTED_END = "Unexpected end of JSON input";
  private static final String UNEXPECTED_NUMBER = "Unexpected number";
  private static final String UNTERMINATED_FRACTION = "Unterminated fractional number";
  private static final String EXPONENT_MISSING = "Exponent part is missing a number";
  private static final String NO_NUMBER_AFTER_MINUS = "No number after minus sign";
  private static final String UNTERMINATED_STRING = "Unterminated string";
  private static final String BAD_ESCAPE = "Bad escaped character";
  private static final String BAD_UNICODE = "Bad Unicode escape";
  private static final String BAD_CONTROL = "Bad control character in string literal";
  private static final String TRAILING = "Unexpected non-whitespace character after JSON";

  private static boolean isWhitespace(char c) {
    return c == ' ' || c == '\t' || c == '\n' || c == '\r';
  }

  /** JSON.parse: throws the runtime's SyntaxError for invalid input. */
  public static Object parse(String input) {
    Parser parser = new Parser(input);
    Object result = parser.parseValue();
    parser.skipWhitespace();
    if (!parser.atEnd()) {
      throw syntaxError(parser.positionError(TRAILING));
    }
    return result;
  }

  private static final class Parser {
    private final String s;
    private final int n;
    private int pos;

    Parser(String s) {
      this.s = s;
      this.n = s.length();
    }

    boolean atEnd() {
      return pos >= n;
    }

    char peek() {
      return s.charAt(pos);
    }

    void skipWhitespace() {
      while (pos < n && isWhitespace(s.charAt(pos))) {
        pos++;
      }
    }

    /**
     * The message suffix V8 adds to a position error: " in JSON at position P (line L column C)". The
     * trailing-character error already names the JSON in its message, and takes " at position ..." instead.
     */
    String positionError(String message) {
      String suffix = message.equals(TRAILING) ? "" : " in JSON";
      int line = 1;
      int lineStart = 0;
      for (int i = 0; i < pos; i++) {
        char c = s.charAt(i);
        if (c == '\r') {
          line++;
          if (i + 1 < n && s.charAt(i + 1) == '\n') {
            lineStart = i + 2;
            i++;
          } else {
            lineStart = i + 1;
          }
        } else if (c == '\n') {
          line++;
          lineStart = i + 1;
        }
      }
      return message + suffix + " at position " + pos + " (line " + line + " column " + (pos - lineStart + 1) + ")";
    }

    /**
     * The token error V8 reports for a character that cannot begin a value or continue a literal: the offending
     * character and a window of the input around it, quoted, with an ellipsis before the opening quote when the
     * window starts past the input's start and one after the closing quote when the input continues past it. An
     * input of at most twenty characters is shown whole.
     */
    String tokenError(int at) {
      String body;
      String leading = "";
      String trailing = "";
      if (n <= 20) {
        body = s;
      } else {
        int start = Math.max(0, at - 10);
        int end = Math.min(n, at + 10);
        body = s.substring(start, end);
        leading = start > 0 ? "..." : "";
        trailing = end < n ? "..." : "";
      }
      return "Unexpected token '" + s.charAt(at) + "', " + leading + "\"" + body + "\"" + trailing
          + " is not valid JSON";
    }

    /** The exact literals that are not JSON: V8 reports them without a token character. */
    private static boolean isBareInvalidLiteral(String s) {
      return s.equals("NaN") || s.equals("Infinity") || s.equals("undefined");
    }

    Object parseValue() {
      skipWhitespace();
      if (atEnd()) {
        throw syntaxError(UNEXPECTED_END);
      }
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
        case '-':
        case '0':
        case '1':
        case '2':
        case '3':
        case '4':
        case '5':
        case '6':
        case '7':
        case '8':
        case '9':
          return parseNumber();
        default:
          if (pos == 0 && isBareInvalidLiteral(s)) {
            throw syntaxError(quote(s) + " is not valid JSON");
          }
          throw syntaxError(tokenError(pos));
      }
    }

    private void expectLiteral(String literal) {
      for (int i = 1; i < literal.length(); i++) {
        if (pos + i >= n) {
          throw syntaxError(UNEXPECTED_END);
        }
        if (s.charAt(pos + i) != literal.charAt(i)) {
          throw syntaxError(tokenError(pos + i));
        }
      }
      pos += literal.length();
    }

    private Object parseObject() {
      pos++;
      JsObject out = new JsObject();
      skipWhitespace();
      if (atEnd()) {
        throw syntaxError(positionError(EXPECTED_PROPERTY_NAME));
      }
      if (peek() == '}') {
        pos++;
        return out;
      }
      while (true) {
        skipWhitespace();
        if (atEnd()) {
          throw syntaxError(positionError(EXPECTED_PROPERTY_NAME));
        }
        if (peek() != '"') {
          throw syntaxError(positionError(EXPECTED_PROPERTY_NAME));
        }
        String key = parseString();
        skipWhitespace();
        if (atEnd()) {
          throw syntaxError(positionError(EXPECTED_COLON));
        }
        if (peek() != ':') {
          throw syntaxError(positionError(EXPECTED_COLON));
        }
        pos++;
        Object value = parseValue();
        out.set(key, value);
        skipWhitespace();
        if (atEnd()) {
          throw syntaxError(positionError(EXPECTED_COMMA_BRACE));
        }
        char c = peek();
        if (c == '}') {
          pos++;
          return out;
        }
        if (c != ',') {
          throw syntaxError(positionError(EXPECTED_COMMA_BRACE));
        }
        pos++;
        skipWhitespace();
        if (atEnd()) {
          throw syntaxError(positionError(EXPECTED_QUOTED_NAME));
        }
        if (peek() != '"') {
          throw syntaxError(positionError(EXPECTED_QUOTED_NAME));
        }
      }
    }

    private Object parseArray() {
      pos++;
      JsArray out = new JsArray();
      skipWhitespace();
      if (atEnd()) {
        throw syntaxError(UNEXPECTED_END);
      }
      if (peek() == ']') {
        pos++;
        return out;
      }
      while (true) {
        out.push(parseValue());
        skipWhitespace();
        if (atEnd()) {
          throw syntaxError(positionError(EXPECTED_COMMA_BRACKET));
        }
        char c = peek();
        if (c == ']') {
          pos++;
          return out;
        }
        if (c != ',') {
          throw syntaxError(positionError(EXPECTED_COMMA_BRACKET));
        }
        pos++;
        skipWhitespace();
        if (atEnd()) {
          throw syntaxError(UNEXPECTED_END);
        }
      }
    }

    private String parseString() {
      pos++;
      StringBuilder sb = new StringBuilder();
      while (true) {
        if (pos >= n) {
          throw syntaxError(positionError(UNTERMINATED_STRING));
        }
        char c = s.charAt(pos);
        if (c == '"') {
          pos++;
          return sb.toString();
        }
        if (c == '\\') {
          pos++;
          if (pos >= n) {
            throw syntaxError(UNEXPECTED_END);
          }
          char esc = s.charAt(pos);
          switch (esc) {
            case '"': sb.append('"'); pos++; break;
            case '\\': sb.append('\\'); pos++; break;
            case '/': sb.append('/'); pos++; break;
            case 'b': sb.append('\b'); pos++; break;
            case 'f': sb.append('\f'); pos++; break;
            case 'n': sb.append('\n'); pos++; break;
            case 'r': sb.append('\r'); pos++; break;
            case 't': sb.append('\t'); pos++; break;
            case 'u':
              pos++;
              for (int k = 0; k < 4; k++) {
                if (pos >= n || !isHexDigit(s.charAt(pos))) {
                  throw syntaxError(positionError(BAD_UNICODE));
                }
                pos++;
              }
              int unit = Integer.parseInt(s.substring(pos - 4, pos), 16);
              sb.append((char) unit);
              break;
            default:
              throw syntaxError(positionError(BAD_ESCAPE));
          }
          continue;
        }
        if (c < 0x20) {
          throw syntaxError(positionError(BAD_CONTROL));
        }
        sb.append(c);
        pos++;
      }
    }

    private String positionError(int at, String message) {
      int saved = pos;
      pos = at;
      String result = positionError(message);
      pos = saved;
      return result;
    }

    private Object parseNumber() {
      int start = pos;
      if (peek() == '-') {
        pos++;
        if (atEnd() || !isDigit(peek())) {
          throw syntaxError(positionError(NO_NUMBER_AFTER_MINUS));
        }
      }
      if (peek() == '0') {
        pos++;
        if (!atEnd() && isDigit(peek())) {
          throw syntaxError(positionError(UNEXPECTED_NUMBER));
        }
      } else {
        while (!atEnd() && isDigit(peek())) {
          pos++;
        }
      }
      if (!atEnd() && peek() == '.') {
        pos++;
        if (atEnd() || !isDigit(peek())) {
          throw syntaxError(positionError(UNTERMINATED_FRACTION));
        }
        while (!atEnd() && isDigit(peek())) {
          pos++;
        }
      }
      if (!atEnd() && (peek() == 'e' || peek() == 'E')) {
        pos++;
        if (!atEnd() && (peek() == '+' || peek() == '-')) {
          pos++;
        }
        if (atEnd() || !isDigit(peek())) {
          throw syntaxError(positionError(EXPONENT_MISSING));
        }
        while (!atEnd() && isDigit(peek())) {
          pos++;
        }
      }
      return Double.parseDouble(s.substring(start, pos));
    }

    private static boolean isDigit(char c) {
      return c >= '0' && c <= '9';
    }

    private static boolean isHexDigit(char c) {
      return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F');
    }
  }

  /** JSON.stringify of a string, with the ECMAScript quote and escape rules. */
  public static String quote(String s) {
    StringBuilder sb = new StringBuilder(s.length() + 2);
    sb.append('"');
    for (int i = 0; i < s.length(); i++) {
      char c = s.charAt(i);
      switch (c) {
        case '"': sb.append("\\\""); break;
        case '\\': sb.append("\\\\"); break;
        case '\b': sb.append("\\b"); break;
        case '\f': sb.append("\\f"); break;
        case '\n': sb.append("\\n"); break;
        case '\r': sb.append("\\r"); break;
        case '\t': sb.append("\\t"); break;
        default:
          if (c < 0x20) {
            sb.append(String.format("\\u%04x", (int) c));
          } else {
            sb.append(c);
          }
      }
    }
    sb.append('"');
    return sb.toString();
  }

  /** JSON.stringify with no replacer and no gap. */
  public static String stringify(Object value) {
    StringBuilder sb = new StringBuilder();
    serialize(value, null, 0, sb, null);
    return sb.toString();
  }

  /** JSON.stringify(value, replacer, gap), where the replacer sees every key's original value. */
  public static String stringify(Object value, BiFunction<String, Object, Object> replacer, String gap) {
    StringBuilder sb = new StringBuilder();
    serialize(value, replacer, 0, sb, gap);
    return sb.toString();
  }

  /** Undefined, functions and symbols vanish; the JSON.stringify of anything else. */
  private static void serialize(Object value, BiFunction<String, Object, Object> replacer, int depth,
      StringBuilder sb, String gap) {
    Object v = replacer == null ? value : replacer.apply("", value);
    if (v == Undefined.VALUE || v instanceof JsFunction || v instanceof JsSymbol) {
      return;
    }
    appendValue(v, replacer, depth, sb, gap);
  }

  private static void appendValue(Object v, BiFunction<String, Object, Object> replacer, int depth,
      StringBuilder sb, String gap) {
    if (v == null || v instanceof Boolean) {
      sb.append(Strings.jsToString(v));
      return;
    }
    if (v instanceof String s) {
      sb.append(quote(s));
      return;
    }
    if (v instanceof Double d) {
      sb.append(NumberJson.print(d));
      return;
    }
    if (v instanceof JsBigInt) {
      throw JsThrow.typeError("Do not know how to serialize a BigInt");
    }
    if (v instanceof JsArray array) {
      sb.append('[');
      boolean first = true;
      for (int i = 0; i < array.length(); i++) {
        if (!first) {
          sb.append(',');
        }
        first = false;
        if (gap != null) {
          sb.append('\n').append(indent(gap, depth + 1));
        }
        // An empty slot reads as undefined: the replacer may replace it, and only then does it print as null.
        Object slot = array.slot(i) == JsArray.HOLE ? Undefined.VALUE : array.get(i);
        Object element = replacer == null ? slot : replacer.apply(String.valueOf(i), slot);
        if (element == Undefined.VALUE || element instanceof JsFunction || element instanceof JsSymbol) {
          sb.append("null");
        } else {
          appendValue(element, replacer, depth + 1, sb, gap);
        }
      }
      if (gap != null && !array.isEmpty()) {
        sb.append('\n').append(indent(gap, depth));
      }
      sb.append(']');
      return;
    }
    if (v instanceof HasOwnKeys object) {
      sb.append('{');
      boolean first = true;
      for (String key : object.keys()) {
        Object raw = object.own(key);
        Object element = replacer == null ? raw : replacer.apply(key, raw);
        if (element == Undefined.VALUE || element instanceof JsFunction || element instanceof JsSymbol) {
          continue;
        }
        if (!first) {
          sb.append(',');
        }
        first = false;
        if (gap != null) {
          sb.append('\n').append(indent(gap, depth + 1));
        }
        sb.append(quote(key)).append(':');
        if (gap != null) {
          sb.append(' ');
        }
        appendValue(element, replacer, depth + 1, sb, gap);
      }
      if (gap != null && !first) {
        sb.append('\n').append(indent(gap, depth));
      }
      sb.append('}');
      return;
    }
    // Symbols and other values without a JSON form.
    sb.append("null");
  }

  private static String indent(String gap, int depth) {
    return gap.repeat(depth);
  }

  /** The number printing of JSON.stringify: finite numbers as the runtime prints them, the rest null. */
  private static final class NumberJson {
    static String print(double d) {
      if (Double.isNaN(d) || Double.isInfinite(d)) {
        return "null";
      }
      return Num.toString(d);
    }
  }

  /** Object.keys of any value with own enumerable properties. */
  public static List<String> keys(Object value) {
    if (value instanceof HasOwnKeys has) {
      return has.keys();
    }
    return List.of();
  }
}
