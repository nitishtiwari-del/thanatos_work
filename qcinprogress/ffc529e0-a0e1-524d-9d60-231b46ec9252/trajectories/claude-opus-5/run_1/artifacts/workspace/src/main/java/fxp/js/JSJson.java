/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js;

import java.util.ArrayList;
import java.util.List;
import java.util.function.BiFunction;

/**
 * {@code JSON.parse} and {@code JSON.stringify}.
 *
 * <p>The parser reports the syntax errors V8 reports, down to the position and the quoted
 * snippet, because they reach the command as the message of a {@code SyntaxError}.</p>
 */
public final class JSJson {

  private JSJson() {
  }

  /**
   * Parses JSON text, as {@code JSON.parse} does.
   *
   * @param text the text to parse
   * @return the value
   * @throws JSError a {@code SyntaxError} when the text is not JSON
   */
  public static Object parse(String text) {
    return new Parser(text).parseText();
  }

  /**
   * Writes a value as JSON, as {@code JSON.stringify} does.
   *
   * @param value the value
   * @param replacer a replacer called with each key and value, or null for none
   * @param indent how many spaces to indent by, 0 for the compact form
   * @return the JSON text, or null when the value itself is not serialisable
   */
  public static String stringify(Object value, BiFunction<String, Object, Object> replacer,
      int indent) {
    return new Writer(replacer, indent).write(value);
  }

  /** How many links of a circular chain V8 prints before eliding the middle. */
  private static final int PRINTED_LINKS = 2;

  /** The recursive-descent parser of JSON text. */
  private static final class Parser {

    private final String text;
    private int position;

    Parser(String text) {
      this.text = text;
    }

    Object parseText() {
      skipWhitespace();
      Object value = parseValue();
      skipWhitespace();
      if (position < text.length()) {
        throw report(position, "Unexpected non-whitespace character after JSON");
      }
      return value;
    }

    private void skipWhitespace() {
      while (position < text.length()) {
        char c = text.charAt(position);
        if (c == ' ' || c == '\t' || c == '\n' || c == '\r') {
          position++;
        } else {
          break;
        }
      }
    }

    private Object parseValue() {
      if (position >= text.length()) {
        throw JSError.syntaxError("Unexpected end of JSON input");
      }
      char c = text.charAt(position);
      switch (c) {
        case '{':
          return parseObject();
        case '[':
          return parseArray();
        case '"':
          return parseString();
        case 't':
          expectWord("true");
          return Boolean.TRUE;
        case 'f':
          expectWord("false");
          return Boolean.FALSE;
        case 'n':
          expectWord("null");
          return JSNull.NULL;
        default:
          if (c == '-' || (c >= '0' && c <= '9')) {
            return parseNumber();
          }
          throw unexpectedToken(position);
      }
    }

    private void expectWord(String word) {
      for (int i = 0; i < word.length(); i++) {
        if (position + i >= text.length()) {
          throw JSError.syntaxError("Unexpected end of JSON input");
        }
        if (text.charAt(position + i) != word.charAt(i)) {
          throw unexpectedToken(position + i);
        }
      }
      position += word.length();
    }

    private JSObject parseObject() {
      JSObject object = new JSObject();
      position++;
      skipWhitespace();
      if (position < text.length() && text.charAt(position) == '}') {
        position++;
        return object;
      }
      boolean first = true;
      while (true) {
        skipWhitespace();
        if (position >= text.length() || text.charAt(position) != '"') {
          throw report(position, first ? "Expected property name or '}' in JSON"
              : "Expected double-quoted property name in JSON");
        }
        String key = parseString();
        skipWhitespace();
        if (position >= text.length() || text.charAt(position) != ':') {
          throw report(position, "Expected ':' after property name in JSON");
        }
        position++;
        skipWhitespace();
        object.put(key, parseValue());
        skipWhitespace();
        if (position < text.length() && text.charAt(position) == ',') {
          position++;
          first = false;
          continue;
        }
        if (position < text.length() && text.charAt(position) == '}') {
          position++;
          return object;
        }
        throw report(position, "Expected ',' or '}' after property value in JSON");
      }
    }

    private JSArray parseArray() {
      JSArray array = new JSArray();
      position++;
      skipWhitespace();
      if (position < text.length() && text.charAt(position) == ']') {
        position++;
        return array;
      }
      while (true) {
        skipWhitespace();
        array.push(parseValue());
        skipWhitespace();
        if (position < text.length() && text.charAt(position) == ',') {
          position++;
          continue;
        }
        if (position < text.length() && text.charAt(position) == ']') {
          position++;
          return array;
        }
        throw report(position, "Expected ',' or ']' after array element in JSON");
      }
    }

    private String parseString() {
      position++;
      StringBuilder value = new StringBuilder();
      while (true) {
        if (position >= text.length()) {
          throw report(text.length(), "Unterminated string in JSON");
        }
        char c = text.charAt(position);
        if (c == '"') {
          position++;
          return value.toString();
        }
        if (c == '\\') {
          position++;
          if (position >= text.length()) {
            throw report(text.length(), "Unterminated string in JSON");
          }
          char escape = text.charAt(position);
          switch (escape) {
            case '"':
            case '\\':
            case '/':
              value.append(escape);
              position++;
              break;
            case 'b':
              value.append('\b');
              position++;
              break;
            case 'f':
              value.append('\f');
              position++;
              break;
            case 'n':
              value.append('\n');
              position++;
              break;
            case 'r':
              value.append('\r');
              position++;
              break;
            case 't':
              value.append('\t');
              position++;
              break;
            case 'u': {
              position++;
              int code = 0;
              for (int i = 0; i < 4; i++) {
                if (position >= text.length()) {
                  throw report(text.length(), "Bad Unicode escape in JSON");
                }
                int digit = hexDigit(text.charAt(position));
                if (digit < 0) {
                  throw report(position, "Bad Unicode escape in JSON");
                }
                code = code * 16 + digit;
                position++;
              }
              value.append((char) code);
              break;
            }
            default:
              throw report(position, "Bad escaped character in JSON");
          }
          continue;
        }
        if (c < 0x20) {
          throw report(position, "Bad control character in string literal in JSON");
        }
        value.append(c);
        position++;
      }
    }

    private static int hexDigit(char c) {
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
      int start = position;
      if (text.charAt(position) == '-') {
        position++;
        if (!isDigit()) {
          throw report(position, "No number after minus sign in JSON");
        }
      }
      if (text.charAt(position) == '0') {
        position++;
        if (isDigit()) {
          throw report(position, "Unexpected number in JSON");
        }
      } else {
        while (isDigit()) {
          position++;
        }
      }
      if (position < text.length() && text.charAt(position) == '.') {
        position++;
        if (!isDigit()) {
          throw report(position, "Unterminated fractional number in JSON");
        }
        while (isDigit()) {
          position++;
        }
      }
      if (position < text.length()
          && (text.charAt(position) == 'e' || text.charAt(position) == 'E')) {
        position++;
        if (position < text.length()
            && (text.charAt(position) == '+' || text.charAt(position) == '-')) {
          position++;
        }
        if (!isDigit()) {
          throw report(position, "Exponent part is missing a number in JSON");
        }
        while (isDigit()) {
          position++;
        }
      }
      return Double.parseDouble(text.substring(start, position));
    }

    private boolean isDigit() {
      return position < text.length() && text.charAt(position) >= '0'
          && text.charAt(position) <= '9';
    }

    /**
     * The error of an unexpected token, which quotes a window of the text around it.
     *
     * @param at the position of the token
     * @return the error to throw
     */
    private JSError unexpectedToken(int at) {
      if (at == 0 && (text.equals("NaN") || text.equals("Infinity")
          || text.equals("undefined"))) {
        return JSError.syntaxError("\"" + text + "\" is not valid JSON");
      }
      int start = Math.max(0, at - 10);
      int end = Math.min(text.length(), at + 10);
      String snippet = (start > 0 ? "..." : "") + "\"" + text.substring(start, end) + "\""
          + (end < text.length() ? "..." : "");
      return JSError.syntaxError("Unexpected token '" + text.charAt(at) + "', " + snippet
          + " is not valid JSON");
    }

    /**
     * The error of a token that is not the one the grammar needs there.
     *
     * @param at the position of the token
     * @param what what was expected, the start of V8's message
     * @return the error to throw
     */
    private JSError report(int at, String what) {
      int line = 1;
      int lastBreak = -1;
      for (int i = 0; i < at && i < text.length(); i++) {
        if (text.charAt(i) == '\n') {
          line++;
          lastBreak = i;
        }
      }
      int column = at - lastBreak;
      return JSError.syntaxError(what + " at position " + at + " (line " + line
          + " column " + column + ")");
    }
  }

  /** The writer of JSON text. */
  private static final class Writer {

    private final BiFunction<String, Object, Object> replacer;
    private final String gap;
    private final List<Object> stack = new ArrayList<>();
    private final List<String> path = new ArrayList<>();

    Writer(BiFunction<String, Object, Object> replacer, int indent) {
      this.replacer = replacer;
      this.gap = " ".repeat(Math.max(0, indent));
    }

    String write(Object value) {
      Object root = value;
      if (replacer != null) {
        root = replacer.apply("", root);
      }
      return serialize(root, "");
    }

    private String serialize(Object value, String indent) {
      if (value == null || value instanceof JSFunction) {
        return null;
      }
      if (value == JSNull.NULL) {
        return "null";
      }
      if (value instanceof Boolean flag) {
        return flag ? "true" : "false";
      }
      if (value instanceof Double number) {
        return Double.isNaN(number) || Double.isInfinite(number) ? "null"
            : JSNumber.toString(number);
      }
      if (value instanceof String text) {
        return quote(text);
      }
      if (value instanceof JSArray array) {
        return serializeArray(array, indent);
      }
      if (value instanceof JSObject object) {
        return serializeObject(object, indent);
      }
      if (value instanceof JSMap) {
        return "{}";
      }
      return null;
    }

    private String serializeArray(JSArray array, String indent) {
      enter(array);
      String inner = indent + gap;
      List<String> parts = new ArrayList<>(array.length());
      for (int i = 0; i < array.length(); i++) {
        Object item = array.get(i);
        if (replacer != null) {
          item = replacer.apply(Integer.toString(i), item);
        }
        path.add(Integer.toString(i));
        String text = serialize(item, inner);
        path.remove(path.size() - 1);
        parts.add(text == null ? "null" : text);
      }
      leave();
      if (parts.isEmpty()) {
        return "[]";
      }
      if (gap.isEmpty()) {
        return "[" + String.join(",", parts) + "]";
      }
      return "[\n" + inner + String.join(",\n" + inner, parts) + "\n" + indent + "]";
    }

    private String serializeObject(JSObject object, String indent) {
      enter(object);
      String inner = indent + gap;
      List<String> parts = new ArrayList<>(object.size());
      for (String key : object.keys()) {
        Object member = object.get(key);
        if (replacer != null) {
          member = replacer.apply(key, member);
        }
        path.add(key);
        String text = serialize(member, inner);
        path.remove(path.size() - 1);
        if (text != null) {
          parts.add(quote(key) + (gap.isEmpty() ? ":" : ": ") + text);
        }
      }
      leave();
      if (parts.isEmpty()) {
        return "{}";
      }
      if (gap.isEmpty()) {
        return "{" + String.join(",", parts) + "}";
      }
      return "{\n" + inner + String.join(",\n" + inner, parts) + "\n" + indent + "}";
    }

    private void enter(Object value) {
      for (int i = 0; i < stack.size(); i++) {
        if (stack.get(i) == value) {
          throw circular(i);
        }
      }
      stack.add(value);
    }

    private void leave() {
      stack.remove(stack.size() - 1);
    }

    /**
     * The {@code TypeError} of a structure that contains itself, with the chain V8 prints.
     *
     * @param from where in the stack the repeated value sits
     * @return the error to throw
     */
    private JSError circular(int from) {
      StringBuilder message = new StringBuilder("Converting circular structure to JSON");
      message.append("\n    --> starting at object with constructor '")
          .append(constructorName(stack.get(from))).append('\'');
      int links = stack.size() - 1 - from;
      boolean elided = false;
      for (int i = from + 1; i < stack.size(); i++) {
        int link = i - from;
        if (links > PRINTED_LINKS + 1 && link > PRINTED_LINKS && link < links) {
          if (!elided) {
            message.append("\n    |     ...");
            elided = true;
          }
          continue;
        }
        message.append("\n    |     ").append(step(stack.get(i - 1), path.get(i - 1)))
            .append(" -> object with constructor '").append(constructorName(stack.get(i)))
            .append('\'');
      }
      message.append("\n    --- ")
          .append(step(stack.get(stack.size() - 1), path.get(path.size() - 1)))
          .append(" closes the circle");
      return JSError.typeError(message.toString());
    }

    private static String step(Object parent, String key) {
      return parent instanceof JSArray ? "index " + key : "property '" + key + "'";
    }

    private static String constructorName(Object value) {
      if (value instanceof JSArray) {
        return "Array";
      }
      if (value instanceof JSObject object) {
        return object.constructorName();
      }
      return "Object";
    }
  }

  /**
   * Quotes a string, as {@code JSON.stringify} quotes one.
   *
   * @param text the string
   * @return the quoted text with the escapes JSON needs
   */
  public static String quote(String text) {
    StringBuilder result = new StringBuilder(text.length() + 2);
    result.append('"');
    for (int i = 0; i < text.length(); i++) {
      char c = text.charAt(i);
      switch (c) {
        case '"':
          result.append("\\\"");
          break;
        case '\\':
          result.append("\\\\");
          break;
        case '\b':
          result.append("\\b");
          break;
        case '\f':
          result.append("\\f");
          break;
        case '\n':
          result.append("\\n");
          break;
        case '\r':
          result.append("\\r");
          break;
        case '\t':
          result.append("\\t");
          break;
        default:
          if (c < 0x20) {
            result.append(unicodeEscape(c));
          } else if (Character.isHighSurrogate(c)) {
            if (i + 1 < text.length() && Character.isLowSurrogate(text.charAt(i + 1))) {
              result.append(c).append(text.charAt(i + 1));
              i++;
            } else {
              result.append(unicodeEscape(c));
            }
          } else if (Character.isLowSurrogate(c)) {
            result.append(unicodeEscape(c));
          } else {
            result.append(c);
          }
          break;
      }
    }
    result.append('"');
    return result.toString();
  }

  private static String unicodeEscape(char c) {
    String hex = Integer.toHexString(c);
    return "\\u" + "0".repeat(4 - hex.length()) + hex;
  }
}
