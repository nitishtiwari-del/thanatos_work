/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js;

import java.math.BigDecimal;
import java.math.BigInteger;
import java.math.MathContext;
import java.math.RoundingMode;

/**
 * Conversions between JavaScript numbers and strings.
 *
 * <p>Every JavaScript number is a double, printed by {@code Number::toString} and read by
 * {@code ToNumber}, {@code parseInt} and {@code parseFloat}.</p>
 */
public final class JSNumber {

  private JSNumber() {
  }

  /**
   * Writes a number as JavaScript writes it.
   *
   * @param value the number
   * @return the string form, as {@code String(value)} produces it
   */
  public static String toString(double value) {
    if (Double.isNaN(value)) {
      return "NaN";
    }
    if (value == 0) {
      return "0";
    }
    if (value < 0) {
      return "-" + toString(-value);
    }
    if (Double.isInfinite(value)) {
      return "Infinity";
    }
    Decimal decimal = shortest(value);
    String digits = decimal.digits;
    int k = digits.length();
    int n = decimal.pointPosition;
    if (k <= n && n <= 21) {
      return digits + "0".repeat(n - k);
    }
    if (0 < n && n <= 21) {
      return digits.substring(0, n) + "." + digits.substring(n);
    }
    if (-6 < n && n <= 0) {
      return "0." + "0".repeat(-n) + digits;
    }
    String exponent = (n - 1 >= 0 ? "e+" : "e-") + Math.abs(n - 1);
    if (k == 1) {
      return digits + exponent;
    }
    return digits.charAt(0) + "." + digits.substring(1) + exponent;
  }

  /** The shortest decimal digits of a number and the position of its decimal point. */
  private record Decimal(String digits, int pointPosition) {
  }

  /**
   * The shortest decimal that reads back as the same double, as JavaScript requires.
   *
   * @param value a finite positive number
   * @return its digits without trailing zeros and the position of the decimal point
   */
  private static Decimal shortest(double value) {
    if (value < Double.MIN_NORMAL) {
      return search(value);
    }
    String printed = Double.toString(value);
    int exponentIndex = printed.indexOf('E');
    String mantissa = exponentIndex < 0 ? printed : printed.substring(0, exponentIndex);
    int exponent = exponentIndex < 0 ? 0 : Integer.parseInt(printed.substring(exponentIndex + 1));
    int dot = mantissa.indexOf('.');
    String plain = mantissa.substring(0, dot) + mantissa.substring(dot + 1);
    int pointPosition = dot + exponent;
    int start = 0;
    while (start < plain.length() - 1 && plain.charAt(start) == '0') {
      start++;
      pointPosition--;
    }
    int end = plain.length();
    while (end > start + 1 && plain.charAt(end - 1) == '0') {
      end--;
    }
    String digits = plain.substring(start, end);
    if (digits.equals("0")) {
      return new Decimal("0", 1);
    }
    return new Decimal(digits, pointPosition);
  }

  /**
   * The shortest decimal of a subnormal number, found by trying one digit more at a time.
   *
   * <p>{@code Double.toString} is not always the shortest for subnormal numbers, so these few
   * values are rounded to each precision in turn until one reads back as the same double.</p>
   *
   * @param value a finite positive number
   * @return its digits without trailing zeros and the position of the decimal point
   */
  private static Decimal search(double value) {
    BigDecimal exact = new BigDecimal(value);
    for (int precision = 1; precision <= 17; precision++) {
      BigDecimal rounded = exact.round(new MathContext(precision, RoundingMode.HALF_EVEN));
      if (rounded.doubleValue() == value) {
        BigDecimal trimmed = rounded.stripTrailingZeros();
        String digits = trimmed.unscaledValue().toString();
        return new Decimal(digits, digits.length() - trimmed.scale());
      }
    }
    throw new IllegalStateException("no decimal round-trips " + value);
  }

  /**
   * Reads a string as {@code Number(string)} reads it.
   *
   * @param text the string
   * @return the number, {@code NaN} when the string is not numeric
   */
  public static double parse(String text) {
    String body = JSString.trim(text);
    if (body.isEmpty()) {
      return 0;
    }
    char first = body.charAt(0);
    if (body.length() > 2 && first == '0') {
      char second = body.charAt(1);
      int radix = second == 'x' || second == 'X' ? 16
          : second == 'o' || second == 'O' ? 8
          : second == 'b' || second == 'B' ? 2 : 0;
      if (radix != 0) {
        return radixLiteral(body.substring(2), radix);
      }
    }
    int index = 0;
    boolean negative = false;
    if (first == '+' || first == '-') {
      negative = first == '-';
      index++;
    }
    if (body.startsWith("Infinity", index) && body.length() == index + 8) {
      return negative ? Double.NEGATIVE_INFINITY : Double.POSITIVE_INFINITY;
    }
    if (!isDecimalLiteral(body, index)) {
      return Double.NaN;
    }
    double magnitude = Double.parseDouble(body.substring(index));
    return negative ? -magnitude : magnitude;
  }

  private static double radixLiteral(String digits, int radix) {
    if (digits.isEmpty()) {
      return Double.NaN;
    }
    BigInteger result = BigInteger.ZERO;
    BigInteger base = BigInteger.valueOf(radix);
    for (int i = 0; i < digits.length(); i++) {
      int digit = digitValue(digits.charAt(i), radix);
      if (digit < 0) {
        return Double.NaN;
      }
      result = result.multiply(base).add(BigInteger.valueOf(digit));
    }
    return result.doubleValue();
  }

  /**
   * Tells whether the rest of the string is a decimal literal.
   *
   * @param text the string
   * @param from the index after an optional sign
   * @return true when {@code Double.parseDouble} may read it
   */
  private static boolean isDecimalLiteral(String text, int from) {
    int index = from;
    int length = text.length();
    boolean digits = false;
    while (index < length && isDigit(text.charAt(index))) {
      index++;
      digits = true;
    }
    if (index < length && text.charAt(index) == '.') {
      index++;
      while (index < length && isDigit(text.charAt(index))) {
        index++;
        digits = true;
      }
    }
    if (!digits) {
      return false;
    }
    if (index < length && (text.charAt(index) == 'e' || text.charAt(index) == 'E')) {
      index++;
      if (index < length && (text.charAt(index) == '+' || text.charAt(index) == '-')) {
        index++;
      }
      boolean exponentDigits = false;
      while (index < length && isDigit(text.charAt(index))) {
        index++;
        exponentDigits = true;
      }
      if (!exponentDigits) {
        return false;
      }
    }
    return index == length;
  }

  private static boolean isDigit(char c) {
    return c >= '0' && c <= '9';
  }

  /**
   * Reads a string as {@code parseInt(string, radix)} reads it.
   *
   * @param text the string
   * @param radix the radix, 0 for an absent one
   * @return the number, {@code NaN} when no digit could be read
   */
  public static double parseInt(String text, int radix) {
    String body = JSString.trim(text);
    int index = 0;
    int sign = 1;
    if (index < body.length() && (body.charAt(index) == '+' || body.charAt(index) == '-')) {
      sign = body.charAt(index) == '-' ? -1 : 1;
      index++;
    }
    int base = radix;
    if (base != 0 && (base < 2 || base > 36)) {
      return Double.NaN;
    }
    if (base == 16 || base == 0) {
      if (index + 1 < body.length() && body.charAt(index) == '0'
          && (body.charAt(index + 1) == 'x' || body.charAt(index + 1) == 'X')) {
        index += 2;
        base = 16;
      } else if (base == 0) {
        base = 10;
      }
    }
    int start = index;
    while (index < body.length() && digitValue(body.charAt(index), base) >= 0) {
      index++;
    }
    if (index == start) {
      return Double.NaN;
    }
    String digits = body.substring(start, index);
    double magnitude = base == 10
        ? Double.parseDouble(digits)
        : new BigInteger(digits, base).doubleValue();
    return sign * magnitude;
  }

  private static int digitValue(char c, int radix) {
    int value = c >= '0' && c <= '9' ? c - '0'
        : c >= 'a' && c <= 'z' ? c - 'a' + 10
        : c >= 'A' && c <= 'Z' ? c - 'A' + 10 : -1;
    return value >= 0 && value < radix ? value : -1;
  }

  /**
   * Tells whether a number is an integer, as {@code Number.isInteger} does.
   *
   * @param value the number
   * @return true for a finite number with no fractional part
   */
  public static boolean isInteger(double value) {
    return !Double.isNaN(value) && !Double.isInfinite(value) && value == Math.floor(value);
  }
}
