package org.formulajs.js;

/**
 * JSON.parse and JSON.stringify, with V8's exact behaviour: the grammar, the values and the
 * SyntaxError messages with their positions and truncated snippets.
 */
public final class Json {
  private Json() {}

  /** JSON.parse. Throws a SyntaxError exception with V8's message on invalid input. */
  public static Object parse(String source) {
    Parser p = new Parser(source);
    Object value = p.parseValue();
    p.skipWhitespace();
    if (p.pos < p.length) {
      throw p.positionError("Unexpected non-whitespace character after JSON", p.pos);
    }
    return value;
  }

  private static final class Parser {
    final String s;
    final int length;
    int pos;

    Parser(String s) {
      this.s = s;
      this.length = s.length();
    }

    private JsException positionError(String message, int position) {
      return new JsException("SyntaxError",
          message + " in JSON at position " + position + " (line 1 column " + (position + 1) + ")");
    }

    private JsException eosError() {
      return new JsException("SyntaxError", "Unexpected end of JSON input");
    }

    /**
     * The "Unexpected token 'C', <snippet> is not valid JSON" error of V8, with its snippet:
     * the whole input when it has at most 20 characters, else a window of up to 20 characters
     * around the error, marked with "..." where it is cut.
     */
    private JsException tokenError(int position) {
      char c = position < length ? s.charAt(position) : ' ';
      StringBuilder out = new StringBuilder("Unexpected token '").append(c).append("', ");
      boolean leading = length > 20 && position >= 10;
      boolean trailing = length > 20 && position + 10 < length;
      if (leading) {
        out.append("...");
      }
      out.append('"');
      if (length <= 20) {
        out.append(s);
      } else {
        int start = Math.max(0, position - 10);
        int end = Math.min(length, position + 10);
        out.append(s, start, end);
      }
      out.append('"');
      if (trailing) {
        out.append("...");
      }
      return new JsException("SyntaxError", out.append(" is not valid JSON").toString());
    }

    void skipWhitespace() {
      while (pos < length) {
        char c = s.charAt(pos);
        if (c == ' ' || c == '\t' || c == '\n' || c == '\r') {
          pos++;
        } else {
          break;
        }
      }
    }

    Object parseValue() {
      if (pos >= length) {
        throw eosError();
      }
      char c = s.charAt(pos);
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
          return expectLiteral("null", null);
        default:
          if (c == '-' || (c >= '0' && c <= '9')) {
            return parseNumber();
          }
          throw tokenError(pos);
      }
    }

    private Object expectLiteral(String literal, Object value) {
      for (int i = 0; i < literal.length(); i++) {
        if (pos + i >= length) {
          throw eosError();
        }
        if (s.charAt(pos + i) != literal.charAt(i)) {
          throw tokenError(pos + i);
        }
      }
      pos += literal.length();
      return value;
    }

    private JsObject parseObject() {
      pos++; // '{'
      JsObject out = new JsObject();
      skipWhitespace();
      if (pos >= length) {
        throw positionError("Expected property name or '}'", pos);
      }
      if (s.charAt(pos) == '}') {
        pos++;
        return out;
      }
      while (true) {
        if (s.charAt(pos) != '"') {
          throw positionError("Expected property name or '}'", pos);
        }
        String key = parseString();
        skipWhitespace();
        if (pos >= length) {
          throw positionError("Expected ':' after property name", pos);
        }
        if (s.charAt(pos) != ':') {
          throw positionError("Expected ':' after property name", pos);
        }
        pos++;
        skipWhitespace();
        Object value = parseValue();
        out.put(key, value);
        skipWhitespace();
        if (pos >= length) {
          throw positionError("Expected ',' or '}' after property value", pos);
        }
        char c = s.charAt(pos);
        if (c == '}') {
          pos++;
          return out;
        }
        if (c != ',') {
          throw positionError("Expected ',' or '}' after property value", pos);
        }
        pos++;
        skipWhitespace();
        if (pos >= length) {
          throw positionError("Expected double-quoted property name", pos);
        }
        if (s.charAt(pos) != '"') {
          throw positionError("Expected double-quoted property name", pos);
        }
      }
    }

    private JsArray parseArray() {
      pos++; // '['
      JsArray out = new JsArray();
      skipWhitespace();
      if (pos >= length) {
        throw eosError();
      }
      if (s.charAt(pos) == ']') {
        pos++;
        return out;
      }
      while (true) {
        Object value = parseValue();
        out.add(value);
        skipWhitespace();
        if (pos >= length) {
          throw positionError("Expected ',' or ']' after array element", pos);
        }
        char c = s.charAt(pos);
        if (c == ']') {
          pos++;
          return out;
        }
        if (c != ',') {
          throw positionError("Expected ',' or ']' after array element", pos);
        }
        pos++;
        skipWhitespace();
        if (pos >= length) {
          throw eosError();
        }
      }
    }

    private String parseString() {
      // Assumes s.charAt(pos) == '"' or a property name position.
      pos++; // '"'
      StringBuilder out = new StringBuilder();
      while (true) {
        if (pos >= length) {
          throw positionError("Unterminated string", pos);
        }
        char c = s.charAt(pos);
        if (c == '"') {
          pos++;
          return out.toString();
        }
        if (c == '\\') {
          pos++;
          if (pos >= length) {
            throw eosError();
          }
          char e = s.charAt(pos);
          switch (e) {
            case '"':
              out.append('"');
              break;
            case '\\':
              out.append('\\');
              break;
            case '/':
              out.append('/');
              break;
            case 'b':
              out.append('\b');
              break;
            case 'f':
              out.append('\f');
              break;
            case 'n':
              out.append('\n');
              break;
            case 'r':
              out.append('\r');
              break;
            case 't':
              out.append('\t');
              break;
            case 'u':
              int code = 0;
              for (int i = 0; i < 4; i++) {
                pos++;
                if (pos >= length) {
                  throw positionError("Bad Unicode escape", pos);
                }
                int digit = Character.digit(s.charAt(pos), 16);
                if (digit < 0) {
                  throw positionError("Bad Unicode escape", pos);
                }
                code = (code << 4) | digit;
              }
              out.append((char) code);
              break;
            default:
              throw positionError("Bad escaped character", pos);
          }
          pos++;
          continue;
        }
        if (c < 0x20) {
          throw positionError("Bad control character in string literal", pos);
        }
        out.append(c);
        pos++;
      }
    }

    private Double parseNumber() {
      int start = pos;
      if (s.charAt(pos) == '-') {
        pos++;
        if (pos >= length) {
          throw positionError("No number after minus sign", pos);
        }
        char c = s.charAt(pos);
        if (c < '0' || c > '9') {
          throw positionError("No number after minus sign", pos);
        }
      }
      // The integer part.
      char first = s.charAt(pos);
      if (first == '0') {
        pos++;
        if (pos < length && s.charAt(pos) >= '0' && s.charAt(pos) <= '9') {
          throw positionError("Unexpected number", pos);
        }
      } else {
        while (pos < length && s.charAt(pos) >= '0' && s.charAt(pos) <= '9') {
          pos++;
        }
      }
      // The fraction part.
      if (pos < length && s.charAt(pos) == '.') {
        pos++;
        boolean any = false;
        while (pos < length && s.charAt(pos) >= '0' && s.charAt(pos) <= '9') {
          pos++;
          any = true;
        }
        if (!any) {
          throw positionError("Unterminated fractional number", pos);
        }
      }
      // The exponent part.
      if (pos < length && (s.charAt(pos) == 'e' || s.charAt(pos) == 'E')) {
        pos++;
        if (pos < length && (s.charAt(pos) == '+' || s.charAt(pos) == '-')) {
          pos++;
        }
        boolean any = false;
        while (pos < length && s.charAt(pos) >= '0' && s.charAt(pos) <= '9') {
          pos++;
          any = true;
        }
        if (!any) {
          throw positionError("Exponent part is missing a number", pos);
        }
      }
      return Double.parseDouble(s.substring(start, pos));
    }
  }

  // ---------------------------------------------------------------------------------------------
  // JSON.stringify
  // ---------------------------------------------------------------------------------------------

  /** JSON.stringify of a value built by the command's encoder. */
  public static String stringify(Object value) {
    StringBuilder out = new StringBuilder();
    writeValue(out, value);
    return out.toString();
  }

  private static void writeValue(StringBuilder out, Object value) {
    if (value == null) {
      out.append("null");
      return;
    }
    if (value instanceof String) {
      writeString(out, (String) value);
      return;
    }
    if (value instanceof Boolean) {
      out.append(value.toString());
      return;
    }
    if (value instanceof Double) {
      double d = (Double) value;
      if (Double.isNaN(d) || Double.isInfinite(d)) {
        out.append("null");
      } else {
        out.append(Num.toJsString(d));
      }
      return;
    }
    if (value instanceof JsArray) {
      JsArray array = (JsArray) value;
      out.append('[');
      for (int i = 0; i < array.size(); i++) {
        if (i > 0) {
          out.append(',');
        }
        writeValue(out, array.get(i));
      }
      out.append(']');
      return;
    }
    if (value instanceof JsObject) {
      JsObject object = (JsObject) value;
      out.append('{');
      boolean first = true;
      for (java.util.Map.Entry<String, Object> entry : object.entrySet()) {
        if (entry.getValue() == Undefined.VALUE) {
          continue;
        }
        if (!first) {
          out.append(',');
        }
        first = false;
        writeString(out, entry.getKey());
        out.append(':');
        writeValue(out, entry.getValue());
      }
      out.append('}');
      return;
    }
    throw new IllegalStateException("cannot stringify " + value.getClass());
  }

  /** JSON.stringify's string quoting, with lone surrogates escaped as V8 writes them. */
  public static void writeString(StringBuilder out, String s) {
    out.append('"');
    for (int i = 0; i < s.length(); i++) {
      char c = s.charAt(i);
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
            out.append("\\u").append(String.format("%04x", (int) c));
          } else if (Character.isHighSurrogate(c) || Character.isLowSurrogate(c)) {
            if (Character.isHighSurrogate(c) && i + 1 < s.length()
                && Character.isLowSurrogate(s.charAt(i + 1))) {
              out.append(c);
            } else if (Character.isLowSurrogate(c) && i > 0
                && Character.isHighSurrogate(s.charAt(i - 1))) {
              out.append(c);
            } else {
              out.append("\\u").append(String.format("%04x", (int) c));
            }
          } else {
            out.append(c);
          }
          break;
      }
    }
    out.append('"');
  }
}
