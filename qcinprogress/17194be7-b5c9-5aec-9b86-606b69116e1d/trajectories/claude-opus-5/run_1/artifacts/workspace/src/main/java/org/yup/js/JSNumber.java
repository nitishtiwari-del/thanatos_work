/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js;

import java.math.BigDecimal;
import java.math.BigInteger;
import java.math.MathContext;
import java.math.RoundingMode;

/** Number printing and parsing by the ECMAScript rules. */
public final class JSNumber {
  private JSNumber() {}

  /** The characters ECMAScript skips around a numeric string. */
  public static boolean isWhitespace(char c) {
    switch (c) {
      case '\t':
      case '\n':
      case 0x0b:
      case '\f':
      case '\r':
      case ' ':
      case 0x00a0:
      case 0x1680:
      case 0x2028:
      case 0x2029:
      case 0x202f:
      case 0x205f:
      case 0x3000:
      case 0xfeff:
        return true;
      default:
        return c >= 0x2000 && c <= 0x200a;
    }
  }

  /** {@code Number.prototype.toString()} for radix 10. */
  public static String toString(double value) {
    if (Double.isNaN(value)) return "NaN";
    if (value == 0.0) return "0";
    if (value < 0) return "-" + toString(-value);
    if (Double.isInfinite(value)) return "Infinity";

    BigDecimal exact = new BigDecimal(value);
    BigDecimal shortest = null;
    for (int precision = 1; precision <= 17; precision++) {
      BigDecimal candidate = exact.round(new MathContext(precision, RoundingMode.HALF_EVEN));
      if (candidate.doubleValue() == value) {
        shortest = candidate.stripTrailingZeros();
        break;
      }
    }
    if (shortest == null) shortest = exact.stripTrailingZeros();

    String digits = shortest.unscaledValue().toString();
    int k = digits.length();
    int n = k - shortest.scale();

    if (k <= n && n <= 21) return digits + "0".repeat(n - k);
    if (0 < n && n <= 21) return digits.substring(0, n) + "." + digits.substring(n);
    if (-6 < n && n <= 0) return "0." + "0".repeat(-n) + digits;
    String mantissa = k == 1 ? digits : digits.charAt(0) + "." + digits.substring(1);
    int exponent = n - 1;
    return mantissa + "e" + (exponent >= 0 ? "+" : "-") + Math.abs(exponent);
  }

  /** {@code Number(string)}: the ECMAScript string-to-number conversion. */
  public static double fromString(String input) {
    int start = 0;
    int end = input.length();
    while (start < end && isWhitespace(input.charAt(start))) start++;
    while (end > start && isWhitespace(input.charAt(end - 1))) end--;
    String text = input.substring(start, end);
    if (text.isEmpty()) return 0;
    if (text.length() > 2 && text.charAt(0) == '0') {
      char marker = text.charAt(1);
      int radix = marker == 'x' || marker == 'X' ? 16 : marker == 'o' || marker == 'O' ? 8
          : marker == 'b' || marker == 'B' ? 2 : 0;
      if (radix != 0) return radixValue(text.substring(2), radix);
    }
    double sign = 1;
    if (text.charAt(0) == '+' || text.charAt(0) == '-') {
      if (text.charAt(0) == '-') sign = -1;
      text = text.substring(1);
    }
    if (text.equals("Infinity")) return sign * Double.POSITIVE_INFINITY;
    if (!isDecimalLiteral(text)) return Double.NaN;
    return sign * parseDecimal(text);
  }

  /** {@code parseFloat(string)}: the longest numeric prefix. */
  public static double parseFloat(String input) {
    int i = 0;
    while (i < input.length() && isWhitespace(input.charAt(i))) i++;
    int start = i;
    if (i < input.length() && (input.charAt(i) == '+' || input.charAt(i) == '-')) i++;
    if (input.startsWith("Infinity", i)) {
      return input.charAt(start) == '-' ? Double.NEGATIVE_INFINITY : Double.POSITIVE_INFINITY;
    }
    int digitsStart = i;
    while (i < input.length() && isDigit(input.charAt(i))) i++;
    boolean anyDigits = i > digitsStart;
    if (i < input.length() && input.charAt(i) == '.') {
      i++;
      int fractionStart = i;
      while (i < input.length() && isDigit(input.charAt(i))) i++;
      anyDigits = anyDigits || i > fractionStart;
    }
    if (!anyDigits) return Double.NaN;
    int afterMantissa = i;
    if (i < input.length() && (input.charAt(i) == 'e' || input.charAt(i) == 'E')) {
      int j = i + 1;
      if (j < input.length() && (input.charAt(j) == '+' || input.charAt(j) == '-')) j++;
      int exponentStart = j;
      while (j < input.length() && isDigit(input.charAt(j))) j++;
      if (j > exponentStart) afterMantissa = j;
    }
    String text = input.substring(start, afterMantissa);
    double sign = 1;
    if (text.startsWith("+") || text.startsWith("-")) {
      if (text.startsWith("-")) sign = -1;
      text = text.substring(1);
    }
    return sign * parseDecimal(text);
  }

  private static boolean isDigit(char c) {
    return c >= '0' && c <= '9';
  }

  private static boolean isDecimalLiteral(String text) {
    int i = 0;
    int length = text.length();
    int integerDigits = 0;
    while (i < length && isDigit(text.charAt(i))) {
      i++;
      integerDigits++;
    }
    int fractionDigits = 0;
    if (i < length && text.charAt(i) == '.') {
      i++;
      while (i < length && isDigit(text.charAt(i))) {
        i++;
        fractionDigits++;
      }
    }
    if (integerDigits == 0 && fractionDigits == 0) return false;
    if (i < length && (text.charAt(i) == 'e' || text.charAt(i) == 'E')) {
      i++;
      if (i < length && (text.charAt(i) == '+' || text.charAt(i) == '-')) i++;
      int exponentDigits = 0;
      while (i < length && isDigit(text.charAt(i))) {
        i++;
        exponentDigits++;
      }
      if (exponentDigits == 0) return false;
    }
    return i == length;
  }

  /** Rounds a validated decimal literal to the nearest double. */
  private static double parseDecimal(String text) {
    String body = text;
    if (body.endsWith(".")) body = body.substring(0, body.length() - 1);
    if (body.startsWith(".")) body = "0" + body;
    int e = body.indexOf('e');
    if (e < 0) e = body.indexOf('E');
    if (e >= 0) {
      String mantissa = body.substring(0, e);
      if (mantissa.endsWith(".")) mantissa = mantissa.substring(0, mantissa.length() - 1);
      if (mantissa.isEmpty()) mantissa = "0";
      body = mantissa + "e" + body.substring(e + 1);
    }
    return Double.parseDouble(body);
  }

  private static double radixValue(String digits, int radix) {
    if (digits.isEmpty()) return Double.NaN;
    BigInteger value = BigInteger.ZERO;
    BigInteger base = BigInteger.valueOf(radix);
    for (int i = 0; i < digits.length(); i++) {
      int digit = Character.digit(digits.charAt(i), radix);
      if (digit < 0) return Double.NaN;
      value = value.multiply(base).add(BigInteger.valueOf(digit));
    }
    return new BigDecimal(value).doubleValue();
  }

  /** {@code ToInt32}, as the bitwise operators of JavaScript use it. */
  public static int toInt32(double value) {
    if (Double.isNaN(value) || Double.isInfinite(value)) return 0;
    double truncated = value < 0 ? Math.ceil(value) : Math.floor(value);
    double wrapped = truncated % 4294967296.0;
    if (wrapped < 0) wrapped += 4294967296.0;
    long bits = (long) wrapped;
    return (int) bits;
  }

  /** {@code Number.isInteger}. */
  public static boolean isInteger(double value) {
    return !Double.isNaN(value) && !Double.isInfinite(value) && Math.floor(value) == value;
  }
}
