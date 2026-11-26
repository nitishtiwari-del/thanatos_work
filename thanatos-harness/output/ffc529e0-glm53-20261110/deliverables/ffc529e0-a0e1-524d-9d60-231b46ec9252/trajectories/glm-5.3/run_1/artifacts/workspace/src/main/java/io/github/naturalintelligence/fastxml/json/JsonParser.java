// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.json;

import io.github.naturalintelligence.fastxml.js.JsArray;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;

/**
 * A JSON parser whose accepted grammar and error messages match the JavaScript runtime's
 * JSON.parse: the same values, the same strictness and the same SyntaxError messages,
 * with the position and line and column the runtime reports.
 */
public final class JsonParser {

  /** The strings the runtime reports as the whole input when it is one of them. */
  private static final String[] KNOWN_NON_JSON = {"NaN", "Infinity", "undefined"};

  private final String text;
  private final int length;
  private int position;

  private JsonParser(String text) {
    this.text = text;
    this.length = text.length();
    this.position = 0;
  }

  /** Parses the text as a JSON value, as JSON.parse does. */
  public static JsValue parse(String text) {
    JsonParser parser = new JsonParser(text);
    JsValue value = parser.parseValue();
    parser.skipWhitespace();
    if (parser.position < parser.length) {
      throw parser.error("Unexpected non-whitespace character after JSON");
    }
    return value;
  }

  // ------------------------------------------------------------------
  // Whitespace
  // ------------------------------------------------------------------

  private void skipWhitespace() {
    while (position < length) {
      int c = text.charAt(position);
      if (c == ' ' || c == '\t' || c == '\n' || c == '\r') {
        position++;
      } else {
        break;
      }
    }
  }

  private boolean at(int codeUnit) {
    return position < length && text.charAt(position) == codeUnit;
  }

  // ------------------------------------------------------------------
  // Values
  // ------------------------------------------------------------------

  private JsValue parseValue() {
    skipWhitespace();
    if (position >= length) {
      throw new JsonParseException("Unexpected end of JSON input");
    }
    char c = text.charAt(position);
    switch (c) {
      case '"':
        return JsValue.of(parseString());
      case '{':
        return parseObject();
      case '[':
        return parseArray();
      case '-':
        return parseNumber();
      default:
        if (c >= '0' && c <= '9') {
          return parseNumber();
        }
        if (c == 't') {
          expectLiteral("true");
          return JsValue.TRUE;
        }
        if (c == 'f') {
          expectLiteral("false");
          return JsValue.FALSE;
        }
        if (c == 'n') {
          expectLiteral("null");
          return JsValue.NULL;
        }
        if (position == 0 && length <= 20) {
          for (String known : KNOWN_NON_JSON) {
            if (text.equals(known)) {
              throw new JsonParseException("\"" + text + "\" is not valid JSON");
            }
          }
        }
        throw unexpectedToken(c);
    }
  }

  /** Consumes the literal, reporting the runtime's error at the first mismatching character. */
  private void expectLiteral(String literal) {
    for (int i = 0; i < literal.length(); i++) {
      if (position + i >= length) {
        position = length;
        throw new JsonParseException("Unexpected end of JSON input");
      }
      if (text.charAt(position + i) != literal.charAt(i)) {
        position += i;
        throw unexpectedToken(text.charAt(position));
      }
    }
    position += literal.length();
  }

  private JsValue parseObject() {
    JsObject object = JsValue.object();
    position++;
    skipWhitespace();
    if (at('}')) {
      position++;
      return object;
    }
    while (true) {
      skipWhitespace();
      if (position >= length) {
        throw error("Expected property name or '}' in JSON");
      }
      if (!at('"')) {
        throw error("Expected property name or '}' in JSON");
      }
      String name = parseString();
      skipWhitespace();
      if (position >= length) {
        throw error("Expected ':' after property name in JSON");
      }
      if (!at(':')) {
        throw error("Expected ':' after property name in JSON");
      }
      position++;
      JsValue value = parseValue();
      object.set(name, value);
      skipWhitespace();
      if (position >= length) {
        throw error("Expected ',' or '}' after property value in JSON");
      }
      char c = text.charAt(position);
      if (c == ',') {
        position++;
        skipWhitespace();
        if (position >= length) {
          throw error("Expected double-quoted property name in JSON");
        }
        if (!at('"')) {
          throw error("Expected double-quoted property name in JSON");
        }
        continue;
      }
      if (c == '}') {
        position++;
        return object;
      }
      throw error("Expected ',' or '}' after property value in JSON");
    }
  }

  private JsValue parseArray() {
    JsArray array = JsValue.array();
    position++;
    skipWhitespace();
    if (at(']')) {
      position++;
      return array;
    }
    while (true) {
      JsValue value = parseValue();
      array.push(value);
      skipWhitespace();
      if (position >= length) {
        throw error("Expected ',' or ']' after array element in JSON");
      }
      char c = text.charAt(position);
      if (c == ',') {
        position++;
        continue;
      }
      if (c == ']') {
        position++;
        return array;
      }
      throw error("Expected ',' or ']' after array element in JSON");
    }
  }

  // ------------------------------------------------------------------
  // Numbers
  // ------------------------------------------------------------------

  private JsValue parseNumber() {
    int start = position;
    if (at('-')) {
      position++;
      if (position >= length) {
        throw error("No number after minus sign in JSON");
      }
      if (!isDigit(text.charAt(position))) {
        throw error("No number after minus sign in JSON");
      }
    }
    if (at('0')) {
      position++;
      if (position < length && isDigit(text.charAt(position))) {
        throw error("Unexpected number in JSON");
      }
    } else {
      while (position < length && isDigit(text.charAt(position))) {
        position++;
      }
    }
    if (at('.')) {
      position++;
      if (position >= length || !isDigit(text.charAt(position))) {
        throw error("Unterminated fractional number in JSON");
      }
      while (position < length && isDigit(text.charAt(position))) {
        position++;
      }
    }
    if (position < length && (text.charAt(position) == 'e' || text.charAt(position) == 'E')) {
      position++;
      if (position < length && (text.charAt(position) == '+' || text.charAt(position) == '-')) {
        position++;
      }
      if (position >= length || !isDigit(text.charAt(position))) {
        throw error("Exponent part is missing a number in JSON");
      }
      while (position < length && isDigit(text.charAt(position))) {
        position++;
      }
    }
    String literal = text.substring(start, position);
    try {
      return JsValue.of(Double.parseDouble(literal));
    } catch (NumberFormatException error) {
      return JsValue.of(Double.NaN);
    }
  }

  private static boolean isDigit(char c) {
    return c >= '0' && c <= '9';
  }

  // ------------------------------------------------------------------
  // Strings
  // ------------------------------------------------------------------

  private String parseString() {
    StringBuilder sb = new StringBuilder();
    position++;
    while (true) {
      if (position >= length) {
        throw error("Unterminated string in JSON");
      }
      char c = text.charAt(position);
      if (c == '"') {
        position++;
        return sb.toString();
      }
      if (c == '\\') {
        position++;
        if (position >= length) {
          throw new JsonParseException("Unexpected end of JSON input");
        }
        char escape = text.charAt(position);
        switch (escape) {
          case '"': sb.append('"'); position++; break;
          case '\\': sb.append('\\'); position++; break;
          case '/': sb.append('/'); position++; break;
          case 'b': sb.append('\b'); position++; break;
          case 'f': sb.append('\f'); position++; break;
          case 'n': sb.append('\n'); position++; break;
          case 'r': sb.append('\r'); position++; break;
          case 't': sb.append('\t'); position++; break;
          case 'u':
            position++;
            sb.append(readHex4());
            break;
          default:
            throw error("Bad escaped character in JSON");
        }
      } else if (c < 0x20) {
        throw error("Bad control character in string literal in JSON");
      } else {
        sb.append(c);
        position++;
      }
    }
  }

  /** Reads four hexadecimal digits as a single code unit. */
  private String readHex4() {
    int value = 0;
    for (int i = 0; i < 4; i++) {
      if (position >= length) {
        throw error("Bad Unicode escape in JSON");
      }
      char c = text.charAt(position);
      int digit = Character.digit(c, 16);
      if (digit < 0) {
        throw error("Bad Unicode escape in JSON");
      }
      value = value * 16 + digit;
      position++;
    }
    return String.valueOf((char) value);
  }

  // ------------------------------------------------------------------
  // Errors
  // ------------------------------------------------------------------

  /** Reports an error with the position of the current character. */
  private JsonParseException error(String message) {
    return new JsonParseException(message + " at position " + position + " (line 1 column "
        + (position + 1) + ")");
  }

  /** Reports the runtime's unexpected token error for the character. */
  private JsonParseException unexpectedToken(char c) {
    String snippet = snippet();
    return new JsonParseException("Unexpected token '" + c + "', " + snippet
        + " is not valid JSON");
  }

  /**
   * Returns the quoted source around the error position: the whole input when it is short,
   * and otherwise a twenty character window with an ellipsis marking each cut.
   */
  private String snippet() {
    if (length <= 20) {
      return "\"" + text + "\"";
    }
    int start = Math.max(0, position - 10);
    int end = Math.min(length, position + 10);
    StringBuilder sb = new StringBuilder();
    if (start > 0) {
      sb.append("...");
    }
    sb.append('"').append(text, start, end).append('"');
    if (end < length) {
      sb.append("...");
    }
    return sb.toString();
  }
}
