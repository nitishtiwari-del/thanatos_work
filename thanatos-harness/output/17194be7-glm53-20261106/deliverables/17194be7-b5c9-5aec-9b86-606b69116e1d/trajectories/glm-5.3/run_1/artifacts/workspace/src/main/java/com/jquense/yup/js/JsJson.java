// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// JSON.parse and JSON.stringify, with the runtime's own syntax errors. Positions are offsets of
// UTF-16 code units, exactly as the runtime counts them, and the runtime's snippet rule puts its
// ellipses outside the quotes and clips the window to ten code units either side of the error.
package com.jquense.yup.js;

import java.util.ArrayList;
import java.util.List;

/** JSON parsing and printing. */
public final class JsJson {
  private JsJson() {}

  /** A stringifier's replacer, called for the root and every member. */
  public interface Replacer {
    Object replace(Object holder, String key, Object value);
  }

  // -------------------------------------------------------------------------------------------------------------------
  // Parsing

  /** JSON.parse. */
  public static Object parse(String input) {
    // The runtime explains a few exact inputs in its own words before it parses anything.
    if (input.equals("NaN") || input.equals("Infinity") || input.equals("undefined")) {
      throw JsError.syntaxError("\"" + input + "\" is not valid JSON");
    }
    Parser parser = new Parser(input);
    Object value = parser.parseValue();
    parser.skipWhitespace();
    if (!parser.atEnd()) {
      throw parser.positionedRaw(
          "Unexpected non-whitespace character after JSON", parser.pos);
    }
    return value;
  }

  static final class Parser {
    private final String src;
    private int pos;
    private int depth;

    Parser(String src) {
      this.src = src;
    }

    boolean atEnd() {
      return pos >= src.length();
    }

    char peek() {
      return src.charAt(pos);
    }

    void skipWhitespace() {
      while (pos < src.length()) {
        char c = src.charAt(pos);
        if (c == ' ' || c == '\t' || c == '\n' || c == '\r') pos++;
        else break;
      }
    }

    JsError syntaxError(String message) {
      return JsError.syntaxError(message);
    }

    JsError positioned(String message, int position) {
      int line = 1;
      int lineStart = 0;
      for (int i = 0; i < position && i < src.length(); i++) {
        char c = src.charAt(i);
        if (c == '\n' || c == '\r') {
          line++;
          lineStart = i + 1;
        }
      }
      return syntaxError(
          message + " in JSON at position " + position + " (line " + line + " column " + (position - lineStart + 1) + ")");
    }

    /** The runtime's message for a position, without the "in JSON" it adds elsewhere. */
    JsError positionedRaw(String message, int position) {
      JsError withIn = positioned(message, position);
      return JsError.syntaxError(
          withIn.getMessage().replace(" in JSON at position", " at position"));
    }

    /** The runtime's snippet of the source around a position. */
    String snippet(int position) {
      int length = src.length();
      if (length <= 20) {
        return "\"" + src + "\"";
      }
      int from = Math.max(0, position - 10);
      int to = Math.min(length, position + 10);
      return (from > 0 ? "..." : "") + "\"" + src.substring(from, to) + "\"" + (to < length ? "..." : "");
    }

    JsError unexpectedToken(int position) {
      char c = position < src.length() ? src.charAt(position) : ' ';
      return syntaxError("Unexpected token '" + c + "', " + snippet(position) + " is not valid JSON");
    }

    void checkDepth() {
      if (depth > 3800) {
        throw JsError.stackOverflow();
      }
    }

    Object parseValue() {
      skipWhitespace();
      if (atEnd()) {
        throw syntaxError("Unexpected end of JSON input");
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
          return expectLiteral("true", Boolean.TRUE);
        case 'f':
          return expectLiteral("false", Boolean.FALSE);
        case 'n':
          return expectLiteral("null", JsNull.NULL);
        default:
          if (c == '-' || (c >= '0' && c <= '9')) return parseNumber();
          throw unexpectedToken(pos);
      }
    }

    private Object expectLiteral(String literal, Object value) {
      for (int i = 0; i < literal.length(); i++) {
        if (atEnd()) throw syntaxError("Unexpected end of JSON input");
        if (src.charAt(pos) != literal.charAt(i)) throw unexpectedToken(pos);
        pos++;
      }
      return value;
    }

    private Object parseNumber() {
      int start = pos;
      if (peek() == '-') {
        pos++;
        if (atEnd() || !isDigit(peek())) {
          throw positioned("No number after minus sign", pos);
        }
      }
      if (peek() == '0') {
        pos++;
        if (!atEnd() && isDigit(peek())) {
          throw positioned("Unexpected number", pos);
        }
      } else {
        while (!atEnd() && isDigit(peek())) pos++;
      }
      if (!atEnd() && peek() == '.') {
        pos++;
        if (atEnd() || !isDigit(peek())) {
          throw positioned("Unterminated fractional number", pos);
        }
        while (!atEnd() && isDigit(peek())) pos++;
      }
      if (!atEnd() && (peek() == 'e' || peek() == 'E')) {
        pos++;
        if (!atEnd() && (peek() == '+' || peek() == '-')) pos++;
        if (atEnd() || !isDigit(peek())) {
          throw positioned("Exponent part is missing a number", pos);
        }
        while (!atEnd() && isDigit(peek())) pos++;
      }
      return JsNumber.toNumber(src.substring(start, pos));
    }

    private String parseString() {
      pos++; // the opening quote
      StringBuilder sb = new StringBuilder();
      for (; ; ) {
        if (atEnd()) {
          throw positioned("Unterminated string", pos);
        }
        char c = peek();
        if (c == '"') {
          pos++;
          return sb.toString();
        }
        if (c == '\\') {
          pos++;
          if (atEnd()) throw syntaxError("Unexpected end of JSON input");
          char escape = peek();
          switch (escape) {
            case '"':
              sb.append('"');
              pos++;
              break;
            case '\\':
              sb.append('\\');
              pos++;
              break;
            case '/':
              sb.append('/');
              pos++;
              break;
            case 'b':
              sb.append('\b');
              pos++;
              break;
            case 'f':
              sb.append('\f');
              pos++;
              break;
            case 'n':
              sb.append('\n');
              pos++;
              break;
            case 'r':
              sb.append('\r');
              pos++;
              break;
            case 't':
              sb.append('\t');
              pos++;
              break;
            case 'u':
              {
                pos++;
                for (int i = 0; i < 4; i++) {
                  if (atEnd()) throw syntaxError("Unexpected end of JSON input");
                  if (!isHex(peek())) throw positioned("Bad Unicode escape", pos);
                  pos++;
                }
                int code =
                    Integer.parseInt(src.substring(pos - 4, pos), 16);
                sb.append((char) code);
                break;
              }
            default:
              throw positioned("Bad escaped character", pos);
          }
          continue;
        }
        if (c < 0x20) {
          throw positioned("Bad control character in string literal", pos);
        }
        sb.append(c);
        pos++;
      }
    }

    private Object parseObject() {
      pos++; // '{'
      checkDepth();
      depth++;
      JsObject object = new JsObject();
      skipWhitespace();
      if (atEnd()) {
        depth--;
        throw positioned("Expected property name or '}'", pos);
      }
      if (peek() == '}') {
        pos++;
        depth--;
        return object;
      }
      if (peek() != '"') {
        depth--;
        throw positioned("Expected property name or '}'", pos);
      }
      for (; ; ) {
        String key = parseString();
        skipWhitespace();
        if (atEnd() || peek() != ':') {
          depth--;
          throw positioned("Expected ':' after property name", pos);
        }
        pos++;
        Object value = parseValue();
        object.set(key, value);
        skipWhitespace();
        if (atEnd()) {
          depth--;
          throw positioned("Expected ',' or '}' after property value", pos);
        }
        if (peek() == ',') {
          pos++;
          skipWhitespace();
          if (atEnd()) {
            depth--;
            throw positioned("Expected double-quoted property name", pos);
          }
          if (peek() != '"') {
            depth--;
            throw positioned("Expected double-quoted property name", pos);
          }
          continue;
        }
        if (peek() == '}') {
          pos++;
          depth--;
          return object;
        }
        depth--;
        throw positioned("Expected ',' or '}' after property value", pos);
      }
    }

    private Object parseArray() {
      pos++; // '['
      checkDepth();
      depth++;
      JsArray array = new JsArray();
      skipWhitespace();
      if (!atEnd() && peek() == ']') {
        pos++;
        depth--;
        return array;
      }
      for (; ; ) {
        array.push(parseValue());
        skipWhitespace();
        if (atEnd()) {
          depth--;
          throw positioned("Expected ',' or ']' after array element", pos);
        }
        if (peek() == ',') {
          pos++;
          skipWhitespace();
          if (atEnd()) {
            depth--;
            throw syntaxError("Unexpected end of JSON input");
          }
          continue;
        }
        if (peek() == ']') {
          pos++;
          depth--;
          return array;
        }
        depth--;
        throw positioned("Expected ',' or ']' after array element", pos);
      }
    }
  }

  private static boolean isDigit(char c) {
    return c >= '0' && c <= '9';
  }

  private static boolean isHex(char c) {
    return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F');
  }

  // -------------------------------------------------------------------------------------------------------------------
  // Printing

  /** JSON.stringify(value), without a replacer or indentation. */
  public static String stringify(Object value) {
    return stringify(value, null, null);
  }

  /**
   * JSON.stringify(value, replacer, indent). Returns null when the value is not representable, the
   * way JSON.stringify returns undefined.
   */
  public static String stringify(Object value, Replacer replacer, String indent) {
    JsObject root = new JsObject();
    root.set("", value);
    StringBuilder sb = new StringBuilder();
    // The replacer runs for the root too, with the empty string as its key.
    Object replaced = replacer == null ? value : replacer.replace(root, "", value);
    if (!writeValue(sb, replaced, replacer, indent, 0)) {
      return null;
    }
    return sb.toString();
  }

  private static boolean writeValue(StringBuilder sb, Object value, Replacer replacer, String indent, int depth) {
    if (value == null) return false; // undefined is not representable
    if (value instanceof OwnMembers members) {
      return writeMembers(sb, members.ownMembers(), replacer, indent, depth);
    }
    if (value instanceof JsNull) {
      sb.append("null");
      return true;
    }
    if (value instanceof Boolean b) {
      sb.append(b ? "true" : "false");
      return true;
    }
    if (value instanceof String s) {
      quote(sb, s);
      return true;
    }
    if (value instanceof Double d) {
      if (d.isNaN() || d.isInfinite()) {
        sb.append("null");
      } else if (d == 0.0 && 1.0 / d < 0) {
        sb.append("0"); // JSON.stringify prints -0 as 0
      } else {
        sb.append(JsNumber.toString(d));
      }
      return true;
    }
    if (value instanceof JsBigInt) {
      throw JsError.typeError("Do not know how to serialize a BigInt");
    }
    if (value instanceof JsSymbol || value instanceof JsFunction) {
      return false;
    }
    if (value instanceof JsArray array) {
      sb.append('[');
      for (int i = 0; i < array.size(); i++) {
        if (i > 0) sb.append(',');
        if (indent != null) {
          sb.append('\n').append(indent.repeat(depth + 1));
        }
        Object member = replacer == null ? array.get(i) : replacer.replace(array, JsObject.keyOfIndex(i), array.get(i));
        if (!writeValue(sb, member, replacer, indent, depth + 1)) {
          sb.append("null");
        }
      }
      if (indent != null && array.size() > 0) {
        sb.append('\n').append(indent.repeat(depth));
      }
      sb.append(']');
      return true;
    }
    if (value instanceof JsObject object) {
      return writeMembers(sb, object, replacer, indent, depth);
    }
    // Dates, regular expressions, errors and schemas have no JSON form of their own.
    return false;
  }

  /** The JSON form of an object's members, which the values that carry their own share. */
  private static boolean writeMembers(StringBuilder sb, JsObject object, Replacer replacer, String indent, int depth) {
    List<String> keys = object.keys();
    // The members that survive: those the replacer keeps and that are not undefined.
    List<String> members = new ArrayList<>();
    List<Object> values = new ArrayList<>();
    for (String key : keys) {
      Object member = object.get(key);
      if (replacer != null) {
        member = replacer.replace(object, key, member);
      }
      if (!representable(member)) continue;
      members.add(key);
      values.add(member);
    }
    if (members.isEmpty()) {
      sb.append("{}");
      return true;
    }
    sb.append('{');
    for (int i = 0; i < members.size(); i++) {
      if (i > 0) sb.append(',');
      if (indent != null) {
        sb.append('\n').append(indent.repeat(depth + 1));
      }
      quote(sb, members.get(i));
      sb.append(indent == null ? ":" : ": ");
      writeValue(sb, values.get(i), replacer, indent, depth + 1);
    }
    if (indent != null) {
      sb.append('\n').append(indent.repeat(depth));
    }
    sb.append('}');
    return true;
  }

  private static boolean representable(Object value) {
    if (value == null) return false; // undefined members are omitted
    return !(value instanceof JsSymbol) && !(value instanceof JsFunction);
  }

  /** JSON.stringify's quoting of a string. */
  public static void quote(StringBuilder sb, String s) {
    sb.append('"');
    for (int i = 0; i < s.length(); i++) {
      char c = s.charAt(i);
      switch (c) {
        case '"':
          sb.append("\\\"");
          break;
        case '\\':
          sb.append("\\\\");
          break;
        case '\b':
          sb.append("\\b");
          break;
        case '\f':
          sb.append("\\f");
          break;
        case '\n':
          sb.append("\\n");
          break;
        case '\r':
          sb.append("\\r");
          break;
        case '\t':
          sb.append("\\t");
          break;
        default:
          if (c < 0x20) {
            sb.append("\\u");
            String hex = Integer.toHexString(c);
            sb.append("0".repeat(4 - hex.length())).append(hex);
          } else if (Character.isHighSurrogate(c) && i + 1 < s.length()
              && Character.isLowSurrogate(s.charAt(i + 1))) {
            sb.append(c).append(s.charAt(i + 1));
            i++;
          } else if (Character.isSurrogate(c)) {
            // A lone surrogate is escaped, the way a well-formed stringify writes one.
            sb.append("\\u");
            String hex = Integer.toHexString(c);
            sb.append("0".repeat(4 - hex.length())).append(hex);
          } else {
            sb.append(c);
          }
      }
    }
    sb.append('"');
  }

  /** The JSON text of a string, used where the command quotes values. */
  public static String quote(String s) {
    StringBuilder sb = new StringBuilder();
    quote(sb, s);
    return sb.toString();
  }
}
