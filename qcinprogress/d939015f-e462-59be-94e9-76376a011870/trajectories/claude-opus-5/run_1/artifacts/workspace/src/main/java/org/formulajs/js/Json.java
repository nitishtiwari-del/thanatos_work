package org.formulajs.js;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * {@code JSON.parse} and {@code JSON.stringify}, including the {@code SyntaxError} messages V8 reports, which the
 * command passes on as request errors.
 *
 * <p>Parsed values are JSON values: {@code null}, {@link Boolean}, {@link Double}, {@link String},
 * {@link List} and {@link LinkedHashMap}.
 */
public final class Json {
  private final String source;
  private int pos;

  private Json(String source) {
    this.source = source;
  }

  public static Object parse(String text) {
    Json parser = new Json(text);
    Object value = parser.parseValue();
    parser.skipWhitespace();
    if (parser.pos < text.length()) {
      throw JSException.syntaxError(
          "Unexpected non-whitespace character after JSON at " + parser.location(parser.pos));
    }
    return value;
  }

  // ---------------------------------------------------------------- parsing

  private Object parseValue() {
    skipWhitespace();
    if (pos >= source.length()) {
      throw endOfInput();
    }
    char c = source.charAt(pos);
    switch (c) {
      case '{':
        return parseObject();
      case '[':
        return parseArray();
      case '"':
        return parseString();
      case 't':
        literal("true");
        return Boolean.TRUE;
      case 'f':
        literal("false");
        return Boolean.FALSE;
      case 'n':
        literal("null");
        return null;
      default:
        if (c == '-' || (c >= '0' && c <= '9')) {
          return parseNumber();
        }
        throw unexpectedToken(pos);
    }
  }

  private Map<String, Object> parseObject() {
    pos++;
    Map<String, Object> members = new LinkedHashMap<>();
    skipWhitespace();
    if (pos < source.length() && source.charAt(pos) == '}') {
      pos++;
      return members;
    }
    if (pos >= source.length() || source.charAt(pos) != '"') {
      throw error("Expected property name or '}'", pos);
    }
    while (true) {
      String key = parseString();
      skipWhitespace();
      if (pos >= source.length() || source.charAt(pos) != ':') {
        throw error("Expected ':' after property name", pos);
      }
      pos++;
      Object value = parseValue();
      members.put(key, value);
      skipWhitespace();
      if (pos < source.length() && source.charAt(pos) == '}') {
        pos++;
        return members;
      }
      if (pos >= source.length() || source.charAt(pos) != ',') {
        throw error("Expected ',' or '}' after property value", pos);
      }
      pos++;
      skipWhitespace();
      if (pos >= source.length() || source.charAt(pos) != '"') {
        throw error("Expected double-quoted property name", pos);
      }
    }
  }

  private List<Object> parseArray() {
    pos++;
    List<Object> elements = new ArrayList<>();
    skipWhitespace();
    if (pos < source.length() && source.charAt(pos) == ']') {
      pos++;
      return elements;
    }
    while (true) {
      elements.add(parseValue());
      skipWhitespace();
      if (pos < source.length() && source.charAt(pos) == ']') {
        pos++;
        return elements;
      }
      if (pos >= source.length() || source.charAt(pos) != ',') {
        throw error("Expected ',' or ']' after array element", pos);
      }
      pos++;
    }
  }

  private String parseString() {
    pos++;
    StringBuilder out = new StringBuilder();
    while (true) {
      if (pos >= source.length()) {
        throw error("Unterminated string", pos);
      }
      char c = source.charAt(pos);
      if (c == '"') {
        pos++;
        return out.toString();
      }
      if (c == '\\') {
        pos++;
        if (pos >= source.length()) {
          throw endOfInput();
        }
        char escape = source.charAt(pos);
        switch (escape) {
          case '"' -> out.append('"');
          case '\\' -> out.append('\\');
          case '/' -> out.append('/');
          case 'b' -> out.append('\b');
          case 'f' -> out.append('\f');
          case 'n' -> out.append('\n');
          case 'r' -> out.append('\r');
          case 't' -> out.append('\t');
          case 'u' -> {
            int value = 0;
            for (int i = 1; i <= 4; i++) {
              if (pos + i >= source.length()) {
                throw error("Bad Unicode escape", pos + i);
              }
              int digit = hexValue(source.charAt(pos + i));
              if (digit < 0) {
                throw error("Bad Unicode escape", pos + i);
              }
              value = value * 16 + digit;
            }
            out.append((char) value);
            pos += 4;
          }
          default -> throw error("Bad escaped character", pos);
        }
        pos++;
        continue;
      }
      if (c < 0x20) {
        throw error("Bad control character in string literal", pos);
      }
      out.append(c);
      pos++;
    }
  }

  private static int hexValue(char c) {
    if (c >= '0' && c <= '9') {
      return c - '0';
    }
    if (c >= 'a' && c <= 'f') {
      return c - 'a' + 10;
    }
    if (c >= 'A' && c <= 'F') {
      return c - 'A' + 10;
    }
    return -1;
  }

  private Double parseNumber() {
    int start = pos;
    if (source.charAt(pos) == '-') {
      pos++;
      if (pos >= source.length() || !isDigit(source.charAt(pos))) {
        throw error("No number after minus sign", pos);
      }
    }
    if (source.charAt(pos) == '0') {
      pos++;
      if (pos < source.length() && isDigit(source.charAt(pos))) {
        throw unexpectedNumber(pos);
      }
    } else {
      while (pos < source.length() && isDigit(source.charAt(pos))) {
        pos++;
      }
    }
    if (pos < source.length() && source.charAt(pos) == '.') {
      pos++;
      if (pos >= source.length() || !isDigit(source.charAt(pos))) {
        throw error("Unterminated fractional number", pos);
      }
      while (pos < source.length() && isDigit(source.charAt(pos))) {
        pos++;
      }
    }
    if (pos < source.length() && (source.charAt(pos) == 'e' || source.charAt(pos) == 'E')) {
      pos++;
      if (pos < source.length() && (source.charAt(pos) == '+' || source.charAt(pos) == '-')) {
        pos++;
      }
      if (pos >= source.length() || !isDigit(source.charAt(pos))) {
        throw error("Exponent part is missing a number", pos);
      }
      while (pos < source.length() && isDigit(source.charAt(pos))) {
        pos++;
      }
    }
    return Double.valueOf(source.substring(start, pos));
  }

  private void literal(String expected) {
    for (int i = 0; i < expected.length(); i++) {
      if (pos + i >= source.length()) {
        throw endOfInput();
      }
      if (source.charAt(pos + i) != expected.charAt(i)) {
        throw unexpectedToken(pos + i);
      }
    }
    pos += expected.length();
  }

  private static boolean isDigit(char c) {
    return c >= '0' && c <= '9';
  }

  private void skipWhitespace() {
    while (pos < source.length()) {
      char c = source.charAt(pos);
      if (c == ' ' || c == '\t' || c == '\n' || c == '\r') {
        pos++;
      } else {
        break;
      }
    }
  }

  // ---------------------------------------------------------------- errors

  private JSException endOfInput() {
    return JSException.syntaxError("Unexpected end of JSON input");
  }

  private JSException unexpectedNumber(int at) {
    return JSException.syntaxError("Unexpected number in JSON at " + location(at));
  }

  private JSException error(String what, int at) {
    return JSException.syntaxError(what + " in JSON at " + location(at));
  }

  /** The error for a token that cannot start a value, which quotes the source around it. */
  private JSException unexpectedToken(int at) {
    if (source.equals("NaN") || source.equals("Infinity") || source.equals("undefined")) {
      return JSException.syntaxError("\"" + source + "\" is not valid JSON");
    }
    String token = String.valueOf(source.charAt(at));
    if (source.length() <= 20) {
      return JSException.syntaxError(
          "Unexpected token '" + token + "', \"" + source + "\" is not valid JSON");
    }
    int start = Math.max(0, at - 10);
    int end = Math.min(source.length(), at + 10);
    String prefix = start > 0 ? "..." : "";
    String suffix = end < source.length() ? "..." : "";
    return JSException.syntaxError("Unexpected token '" + token + "', " + prefix + "\""
        + source.substring(start, end) + "\"" + suffix + " is not valid JSON");
  }

  /** {@code position N (line L column C)}, with lines counted as V8's scripts count them. */
  private String location(int at) {
    int line = 1;
    int lineStart = 0;
    int i = 0;
    while (i < at) {
      char c = source.charAt(i);
      if (c == '\r') {
        if (i + 1 < source.length() && source.charAt(i + 1) == '\n') {
          i++;
        }
        line++;
        lineStart = i + 1;
      } else if (c == '\n' || c == '\u2028' || c == '\u2029') {
        line++;
        lineStart = i + 1;
      }
      i++;
    }
    return "position " + at + " (line " + line + " column " + (at - lineStart + 1) + ")";
  }

  // ---------------------------------------------------------------- writing

  /** {@code JSON.stringify} for the values the command answers with. */
  public static String stringify(Object value) {
    StringBuilder out = new StringBuilder();
    write(out, value);
    return out.toString();
  }

  private static void write(StringBuilder out, Object value) {
    if (value == null) {
      out.append("null");
      return;
    }
    if (value instanceof String text) {
      writeString(out, text);
      return;
    }
    if (value instanceof Double number) {
      if (number.isNaN() || number.isInfinite()) {
        out.append("null");
      } else {
        out.append(JSNumber.toStr(number));
      }
      return;
    }
    if (value instanceof Boolean flag) {
      out.append(flag ? "true" : "false");
      return;
    }
    if (value instanceof List<?> list) {
      out.append('[');
      for (int i = 0; i < list.size(); i++) {
        if (i > 0) {
          out.append(',');
        }
        write(out, list.get(i));
      }
      out.append(']');
      return;
    }
    if (value instanceof Map<?, ?> map) {
      out.append('{');
      boolean first = true;
      for (Map.Entry<?, ?> entry : map.entrySet()) {
        if (!first) {
          out.append(',');
        }
        first = false;
        writeString(out, String.valueOf(entry.getKey()));
        out.append(':');
        write(out, entry.getValue());
      }
      out.append('}');
      return;
    }
    throw new IllegalArgumentException("not a JSON value: " + value.getClass());
  }

  private static void writeString(StringBuilder out, String text) {
    out.append('"');
    for (int i = 0; i < text.length(); i++) {
      char c = text.charAt(i);
      switch (c) {
        case '"' -> out.append("\\\"");
        case '\\' -> out.append("\\\\");
        case '\b' -> out.append("\\b");
        case '\f' -> out.append("\\f");
        case '\n' -> out.append("\\n");
        case '\r' -> out.append("\\r");
        case '\t' -> out.append("\\t");
        default -> {
          if (c < 0x20 || isLoneSurrogate(text, i, c)) {
            out.append(String.format("\\u%04x", (int) c));
          } else {
            out.append(c);
          }
        }
      }
    }
    out.append('"');
  }

  private static boolean isLoneSurrogate(String text, int index, char c) {
    if (Character.isHighSurrogate(c)) {
      return index + 1 >= text.length() || !Character.isLowSurrogate(text.charAt(index + 1));
    }
    if (Character.isLowSurrogate(c)) {
      return index == 0 || !Character.isHighSurrogate(text.charAt(index - 1));
    }
    return false;
  }
}
