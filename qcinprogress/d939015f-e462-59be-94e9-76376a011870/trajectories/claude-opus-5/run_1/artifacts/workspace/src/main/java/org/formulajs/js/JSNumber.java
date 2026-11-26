package org.formulajs.js;

import java.math.BigDecimal;
import java.math.BigInteger;
import java.math.RoundingMode;

/**
 * Number conversions with ECMAScript semantics: {@code Number::toString}, {@code ToNumber} of a string,
 * {@code parseFloat}, {@code parseInt}, {@code Number.prototype.toFixed} and {@code Number.prototype.toString(radix)}.
 */
public final class JSNumber {
  private static final String DIGITS = "0123456789abcdefghijklmnopqrstuvwxyz";

  private JSNumber() {}

  // ---------------------------------------------------------------- Number::toString

  /** {@code String(x)} for a number, as ECMAScript's Number::toString with radix 10 writes it. */
  public static String toStr(double x) {
    if (Double.isNaN(x)) {
      return "NaN";
    }
    if (x == 0) {
      return "0";
    }
    if (x < 0) {
      return "-" + toStr(-x);
    }
    if (Double.isInfinite(x)) {
      return "Infinity";
    }
    Decimal dec = shortest(x);
    String s = dec.digits;
    int k = s.length();
    int n = dec.pointPosition;
    StringBuilder out = new StringBuilder();
    if (k <= n && n <= 21) {
      out.append(s);
      out.repeat('0', n - k);
    } else if (0 < n && n <= 21) {
      out.append(s, 0, n).append('.').append(s, n, k);
    } else if (-6 < n && n <= 0) {
      out.append("0.");
      out.repeat('0', -n);
      out.append(s);
    } else {
      out.append(s.charAt(0));
      if (k != 1) {
        out.append('.').append(s, 1, k);
      }
      out.append('e').append(n - 1 >= 0 ? '+' : '-').append(Math.abs(n - 1));
    }
    return out.toString();
  }

  /** The shortest decimal representation of a positive finite double: significant digits and the point position. */
  private record Decimal(String digits, int pointPosition) {}

  private static Decimal shortest(double x) {
    String raw = Double.toString(x);
    int e = raw.indexOf('E');
    int exponent = 0;
    if (e >= 0) {
      exponent = Integer.parseInt(raw.substring(e + 1));
      raw = raw.substring(0, e);
    }
    int dot = raw.indexOf('.');
    String digits;
    int point;
    if (dot >= 0) {
      digits = raw.substring(0, dot) + raw.substring(dot + 1);
      point = dot;
    } else {
      digits = raw;
      point = raw.length();
    }
    int start = 0;
    while (start < digits.length() - 1 && digits.charAt(start) == '0') {
      start++;
      point--;
    }
    int end = digits.length();
    while (end > start + 1 && digits.charAt(end - 1) == '0') {
      end--;
    }
    String significant = digits.substring(start, end);
    int pointPosition = point + exponent;
    if (significant.length() == 2) {
      // Java always writes a digit after the point, so a one digit value may round trip as well.
      String rounded = roundToOneDigit(significant);
      int roundedPoint = rounded.length() > 1 ? pointPosition + 1 : pointPosition;
      String candidate = rounded.substring(0, 1) + "e" + (roundedPoint - 1);
      if (Double.parseDouble(candidate) == x) {
        return new Decimal(rounded.substring(0, 1), roundedPoint);
      }
    }
    return new Decimal(significant, pointPosition);
  }

  /** The two digits rounded to one, which carries to "10" when they round up past nine. */
  private static String roundToOneDigit(String digits) {
    int first = digits.charAt(0) - '0';
    if (digits.charAt(1) >= '5') {
      first++;
    }
    return first == 10 ? "10" : String.valueOf((char) ('0' + first));
  }

  // ---------------------------------------------------------------- ToNumber(String)

  /** {@code ToNumber} applied to a string, which is {@code Number(text)}. */
  public static double fromString(String text) {
    int length = text.length();
    int from = 0;
    int to = length;
    while (from < to && isStrWhiteSpace(text.charAt(from))) {
      from++;
    }
    while (to > from && isStrWhiteSpace(text.charAt(to - 1))) {
      to--;
    }
    if (from == to) {
      return 0;
    }
    String body = text.substring(from, to);
    if (body.length() > 2 && body.charAt(0) == '0') {
      char marker = body.charAt(1);
      int radix = marker == 'x' || marker == 'X' ? 16 : marker == 'o' || marker == 'O' ? 8
          : marker == 'b' || marker == 'B' ? 2 : 0;
      if (radix != 0) {
        return parseRadixDigits(body.substring(2), radix);
      }
    }
    return parseDecimalLiteral(body, true);
  }

  /** The value of a complete StrDecimalLiteral, or NaN. {@code signed} allows a leading plus or minus. */
  private static double parseDecimalLiteral(String body, boolean signed) {
    int i = 0;
    int sign = 1;
    if (signed && i < body.length() && (body.charAt(i) == '+' || body.charAt(i) == '-')) {
      sign = body.charAt(i) == '-' ? -1 : 1;
      i++;
    }
    int end = scanDecimalDigits(body, i);
    if (end == i || end != body.length()) {
      return Double.NaN;
    }
    if (body.startsWith("Infinity", i)) {
      return sign > 0 ? Double.POSITIVE_INFINITY : Double.NEGATIVE_INFINITY;
    }
    return sign * Double.parseDouble(body.substring(i, end));
  }

  /**
   * The end of the longest StrUnsignedDecimalLiteral starting at {@code start}, or {@code start} when there is none.
   */
  private static int scanDecimalDigits(String s, int start) {
    if (s.startsWith("Infinity", start)) {
      return start + 8;
    }
    int i = start;
    int integerDigits = 0;
    while (i < s.length() && isDigit(s.charAt(i))) {
      i++;
      integerDigits++;
    }
    int fractionDigits = 0;
    if (i < s.length() && s.charAt(i) == '.') {
      i++;
      while (i < s.length() && isDigit(s.charAt(i))) {
        i++;
        fractionDigits++;
      }
    }
    if (integerDigits == 0 && fractionDigits == 0) {
      return start;
    }
    int afterMantissa = i;
    if (i < s.length() && (s.charAt(i) == 'e' || s.charAt(i) == 'E')) {
      i++;
      if (i < s.length() && (s.charAt(i) == '+' || s.charAt(i) == '-')) {
        i++;
      }
      int exponentDigits = 0;
      while (i < s.length() && isDigit(s.charAt(i))) {
        i++;
        exponentDigits++;
      }
      if (exponentDigits == 0) {
        return afterMantissa;
      }
    }
    return i;
  }

  private static double parseRadixDigits(String digits, int radix) {
    if (digits.isEmpty()) {
      return Double.NaN;
    }
    for (int i = 0; i < digits.length(); i++) {
      if (digitValue(digits.charAt(i)) < 0 || digitValue(digits.charAt(i)) >= radix) {
        return Double.NaN;
      }
    }
    return new BigInteger(digits, radix).doubleValue();
  }

  // ---------------------------------------------------------------- parseFloat / parseInt

  /** The global {@code parseFloat} function applied to a string. */
  public static double parseFloat(String text) {
    int i = 0;
    while (i < text.length() && isStrWhiteSpace(text.charAt(i))) {
      i++;
    }
    int start = i;
    if (i < text.length() && (text.charAt(i) == '+' || text.charAt(i) == '-')) {
      i++;
    }
    int end = scanDecimalDigits(text, i);
    if (end == i) {
      return Double.NaN;
    }
    String body = text.substring(start, end);
    if (body.endsWith("Infinity")) {
      return body.startsWith("-") ? Double.NEGATIVE_INFINITY : Double.POSITIVE_INFINITY;
    }
    return Double.parseDouble(body);
  }

  /** The global {@code parseInt} function. A radix of 0 stands for an absent one. */
  public static double parseInt(String text, int radix) {
    int i = 0;
    while (i < text.length() && isStrWhiteSpace(text.charAt(i))) {
      i++;
    }
    int sign = 1;
    if (i < text.length() && (text.charAt(i) == '+' || text.charAt(i) == '-')) {
      sign = text.charAt(i) == '-' ? -1 : 1;
      i++;
    }
    int r = radix;
    boolean stripPrefix = true;
    if (r != 0) {
      if (r < 2 || r > 36) {
        return Double.NaN;
      }
      if (r != 16) {
        stripPrefix = false;
      }
    } else {
      r = 10;
    }
    if (stripPrefix && i + 1 < text.length() && text.charAt(i) == '0'
        && (text.charAt(i + 1) == 'x' || text.charAt(i + 1) == 'X')) {
      i += 2;
      r = 16;
    }
    int start = i;
    while (i < text.length()) {
      int value = digitValue(text.charAt(i));
      if (value < 0 || value >= r) {
        break;
      }
      i++;
    }
    if (i == start) {
      return Double.NaN;
    }
    String digits = text.substring(start, i);
    double magnitude = digits.length() <= 15 && r <= 16
        ? Long.parseLong(digits, r)
        : new BigInteger(digits, r).doubleValue();
    return sign * magnitude;
  }

  private static int digitValue(char c) {
    if (c >= '0' && c <= '9') {
      return c - '0';
    }
    if (c >= 'a' && c <= 'z') {
      return c - 'a' + 10;
    }
    if (c >= 'A' && c <= 'Z') {
      return c - 'A' + 10;
    }
    return -1;
  }

  private static boolean isDigit(char c) {
    return c >= '0' && c <= '9';
  }

  /** StrWhiteSpace: WhiteSpace or LineTerminator. */
  public static boolean isStrWhiteSpace(char c) {
    switch (c) {
      case '\t':
      case '\n':
      case '\u000b':
      case '\f':
      case '\r':
      case ' ':
      case '\u00a0':
      case '\u1680':
      case '\u2028':
      case '\u2029':
      case '\u202f':
      case '\u205f':
      case '\u3000':
      case '\ufeff':
        return true;
      default:
        return c >= '\u2000' && c <= '\u200a';
    }
  }

  // ---------------------------------------------------------------- toFixed

  /** {@code Number.prototype.toFixed}. */
  public static String toFixed(double x, double fractionDigits) {
    double integer = JS.toIntegerOrInfinity(fractionDigits);
    if (integer < 0 || integer > 100) {
      throw JSException.rangeError("toFixed() digits argument must be between 0 and 100");
    }
    int f = (int) integer;
    if (Double.isNaN(x)) {
      return "NaN";
    }
    String sign = "";
    double value = x;
    if (value < 0) {
      sign = "-";
      value = -value;
    }
    if (value >= 1e21) {
      return sign + toStr(value);
    }
    BigDecimal rounded = new BigDecimal(value).setScale(f, RoundingMode.HALF_UP);
    return sign + rounded.toPlainString();
  }

  // ---------------------------------------------------------------- toString(radix)

  /** {@code Number.prototype.toString(radix)}, ported from V8's DoubleToRadixCString. */
  public static String toRadixString(double value, int radix) {
    if (radix < 2 || radix > 36) {
      throw JSException.rangeError("toString() radix argument must be between 2 and 36");
    }
    if (radix == 10) {
      return toStr(value);
    }
    if (Double.isNaN(value)) {
      return "NaN";
    }
    if (Double.isInfinite(value)) {
      return value > 0 ? "Infinity" : "-Infinity";
    }
    if (value == 0) {
      return "0";
    }
    final int bufferSize = 2200;
    char[] buffer = new char[bufferSize];
    int integerCursor = bufferSize / 2;
    int fractionCursor = integerCursor;

    boolean negative = value < 0;
    double v = negative ? -value : value;

    double integer = Math.floor(v);
    double fraction = v - integer;
    double delta = 0.5 * (Math.nextUp(v) - v);
    delta = Math.max(Double.MIN_VALUE, delta);
    if (fraction >= delta) {
      buffer[fractionCursor++] = '.';
      do {
        fraction *= radix;
        delta *= radix;
        int digit = (int) fraction;
        buffer[fractionCursor++] = DIGITS.charAt(digit);
        fraction -= digit;
        if (fraction > 0.5 || (fraction == 0.5 && (digit & 1) != 0)) {
          if (fraction + delta > 1) {
            while (true) {
              fractionCursor--;
              if (fractionCursor == bufferSize / 2) {
                integer += 1;
                break;
              }
              char c = buffer[fractionCursor];
              digit = c > '9' ? (c - 'a' + 10) : (c - '0');
              if (digit + 1 < radix) {
                buffer[fractionCursor++] = DIGITS.charAt(digit + 1);
                break;
              }
            }
            break;
          }
        }
      } while (fraction >= delta);
    }

    while (exponent(integer / radix) > 0) {
      integer /= radix;
      buffer[--integerCursor] = '0';
    }
    do {
      double remainder = integer % radix;
      buffer[--integerCursor] = DIGITS.charAt((int) remainder);
      integer = (integer - remainder) / radix;
    } while (integer > 0);

    StringBuilder out = new StringBuilder();
    if (negative) {
      out.append('-');
    }
    out.append(buffer, integerCursor, fractionCursor - integerCursor);
    return out.toString();
  }

  /** V8's {@code Double::Exponent}: the exponent of the value seen as a 53 bit significand times a power of two. */
  private static int exponent(double d) {
    long bits = Double.doubleToRawLongBits(d);
    int biased = (int) ((bits >>> 52) & 0x7ff);
    if (biased == 0) {
      return -1074;
    }
    return biased - 1075;
  }
}
