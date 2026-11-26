// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

import java.math.BigDecimal;
import java.math.BigInteger;
import java.math.MathContext;
import java.math.RoundingMode;

/**
 * The number behaviour of the JavaScript runtime the ported library relies on: the exact
 * string a number converts to, the exact number a string converts to, and parseInt's loose
 * parsing, all matching ECMAScript's algorithms.
 */
public final class JsNumbers {

  /** The smallest positive normalised double, below which the exact digit search is used. */
  private static final double MIN_NORMAL = Double.parseDouble("2.2250738585072014E-308");

  private JsNumbers() {
  }

  /**
   * Returns the string ECMAScript's Number::toString produces for the double: the shortest
   * decimal digit string that reads back as the same value, written in positional or
   * exponential form exactly as the algorithm chooses.
   */
  public static String numberToString(double value) {
    if (value != value) {
      return "NaN";
    }
    if (value == Double.POSITIVE_INFINITY) {
      return "Infinity";
    }
    if (value == Double.NEGATIVE_INFINITY) {
      return "-Infinity";
    }
    if (value == 0) {
      return "0";
    }
    boolean negative = value < 0;
    double magnitude = Math.abs(value);
    String text = Double.toString(magnitude);
    if (magnitude >= MIN_NORMAL) {
      int[] parts = plainDigits(Double.toString(magnitude));
      StringBuilder digits = new StringBuilder();
      for (int i = 1; i < parts.length; i++) {
        digits.append((char) ('0' + parts[i]));
      }
      return format(negative, digits.toString(), parts[0]);
    }
    int[] parts = exactShortestDigits(magnitude);
    StringBuilder digits = new StringBuilder();
    for (int i = 1; i < parts.length; i++) {
      digits.append((char) ('0' + parts[i]));
    }
    return format(negative, digits.toString(), parts[0]);
  }

  /** Finds the shortest digits and the decimal exponent by rounding the exact value. */
  private static int[] exactShortestDigits(double magnitude) {
    BigDecimal exact = new BigDecimal(magnitude);
    for (int precision = 1; precision <= 17; precision++) {
      BigDecimal rounded = exact.round(new MathContext(precision, RoundingMode.HALF_EVEN));
      if (rounded.doubleValue() == magnitude) {
        return plainDigits(rounded.abs().toPlainString());
      }
    }
    return plainDigits(exact.abs().toPlainString());
  }

  /**
   * Splits a decimal rendering, with or without an exponent, into its significant digits and
   * the decimal exponent n, so that the digits times ten to the n minus the digit count
   * equals the rendered value.
   */
  private static int[] plainDigits(String text) {
    int exponentAt = text.indexOf('E');
    int exp10 = 0;
    String mantissa = text;
    if (exponentAt >= 0) {
      exp10 = Integer.parseInt(text.substring(exponentAt + 1));
      mantissa = text.substring(0, exponentAt);
    }
    int dot = mantissa.indexOf('.');
    String intPart = dot >= 0 ? mantissa.substring(0, dot) : mantissa;
    String fracPart = dot >= 0 ? mantissa.substring(dot + 1) : "";
    String combined = intPart + fracPart;
    int first = 0;
    while (first < combined.length() && combined.charAt(first) == '0') {
      first++;
    }
    int last = combined.length();
    while (last > first && combined.charAt(last - 1) == '0') {
      last--;
    }
    int[] result = new int[last - first + 1];
    result[0] = intPart.length() - first + exp10;
    for (int i = first; i < last; i++) {
      result[i - first + 1] = combined.charAt(i) - '0';
    }
    return result;
  }

  /** Formats the digits and decimal exponent per ECMAScript's Number::toString. */
  private static String format(boolean negative, String digits, int exponent) {
    int k = digits.length();
    StringBuilder sb = new StringBuilder();
    if (negative) {
      sb.append('-');
    }
    if (k <= exponent && exponent <= 21) {
      sb.append(digits);
      for (int i = 0; i < exponent - k; i++) {
        sb.append('0');
      }
    } else if (0 < exponent && exponent <= 21) {
      sb.append(digits, 0, exponent);
      sb.append('.');
      sb.append(digits.substring(exponent));
    } else if (-6 < exponent && exponent <= 0) {
      sb.append("0.");
      for (int i = 0; i < -exponent; i++) {
        sb.append('0');
      }
      sb.append(digits);
    } else {
      sb.append(digits.charAt(0));
      if (k > 1) {
        sb.append('.');
        sb.append(digits.substring(1));
      }
      sb.append('e');
      int power = exponent - 1;
      if (power >= 0) {
        sb.append('+');
      }
      sb.append(power);
    }
    return sb.toString();
  }

  /** Returns true when the value is a finite double, as JavaScript's isFinite does. */
  public static boolean isFinite(JsValue value) {
    double number = value.toNumber();
    return number == number && number != Double.POSITIVE_INFINITY
        && number != Double.NEGATIVE_INFINITY;
  }

  /** Returns JavaScript's {@code Number(value)} conversion of the value. */
  public static double toNumber(JsValue value) {
    if (value.isUndefined()) {
      return Double.NaN;
    }
    if (value.isNull()) {
      return 0;
    }
    if (value.isNumber()) {
      return value.asNumber();
    }
    if (value.isBoolean()) {
      return value.asBoolean() ? 1 : 0;
    }
    if (value.isString()) {
      return stringToNumber(value.asString());
    }
    if (value.isArray()) {
      if (value.length() == 0) {
        return 0;
      }
      if (value.length() == 1) {
        return toNumber(value.getElement(0));
      }
      return Double.NaN;
    }
    return Double.NaN;
  }

  /** Returns ECMAScript's StringToNumber conversion of the text. */
  public static double stringToNumber(String text) {
    String trimmed = JsStrings.trim(text);
    if (trimmed.isEmpty()) {
      return 0;
    }
    if ("Infinity".equals(trimmed) || "+Infinity".equals(trimmed)) {
      return Double.POSITIVE_INFINITY;
    }
    if ("-Infinity".equals(trimmed)) {
      return Double.NEGATIVE_INFINITY;
    }
    if (trimmed.length() >= 2 && trimmed.charAt(0) == '0') {
      char second = trimmed.charAt(1);
      if (second == 'x' || second == 'X') {
        return parseInteger(trimmed.substring(2), 16);
      }
      if (second == 'b' || second == 'B') {
        return parseInteger(trimmed.substring(2), 2);
      }
      if (second == 'o' || second == 'O') {
        return parseInteger(trimmed.substring(2), 8);
      }
    }
    if (!isDecimalSyntax(trimmed)) {
      return Double.NaN;
    }
    try {
      return Double.parseDouble(trimmed);
    } catch (NumberFormatException error) {
      return Double.NaN;
    }
  }

  /** Returns true when the text is ECMAScript's StrDecimalLiteral. */
  private static boolean isDecimalSyntax(String text) {
    int i = 0;
    int length = text.length();
    if (i < length && (text.charAt(i) == '+' || text.charAt(i) == '-')) {
      i++;
    }
    int integerDigits = 0;
    while (i < length && text.charAt(i) >= '0' && text.charAt(i) <= '9') {
      i++;
      integerDigits++;
    }
    int fractionDigits = 0;
    if (i < length && text.charAt(i) == '.') {
      i++;
      while (i < length && text.charAt(i) >= '0' && text.charAt(i) <= '9') {
        i++;
        fractionDigits++;
      }
    }
    int exponentDigits = 0;
    if (i < length && (text.charAt(i) == 'e' || text.charAt(i) == 'E')) {
      i++;
      if (i < length && (text.charAt(i) == '+' || text.charAt(i) == '-')) {
        i++;
      }
      while (i < length && text.charAt(i) >= '0' && text.charAt(i) <= '9') {
        i++;
        exponentDigits++;
      }
      if (exponentDigits == 0) {
        return false;
      }
    }
    if (integerDigits == 0 && fractionDigits == 0) {
      return false;
    }
    return i == length;
  }

  /** Returns ECMAScript's parseInt(text, radix), including its loose prefix parsing. */
  public static double parseInteger(String text, int radix) {
    String trimmed = JsStrings.trim(text);
    int i = 0;
    int length = trimmed.length();
    boolean negative = false;
    if (i < length && (trimmed.charAt(i) == '+' || trimmed.charAt(i) == '-')) {
      negative = trimmed.charAt(i) == '-';
      i++;
    }
    int base = radix;
    if (base != 0) {
      if (base < 2 || base > 36) {
        return Double.NaN;
      }
    } else {
      base = 10;
    }
    if (base == 16 && i + 1 < length && trimmed.charAt(i) == '0'
        && (trimmed.charAt(i + 1) == 'x' || trimmed.charAt(i + 1) == 'X')) {
      i += 2;
    }
    int end = i;
    while (end < length) {
      int digit = digitValue(trimmed.charAt(end));
      if (digit < 0 || digit >= base) {
        break;
      }
      end++;
    }
    if (end == i) {
      return Double.NaN;
    }
    double value = bigIntegerToDouble(new BigInteger(trimmed.substring(i, end), base));
    return negative ? -value : value;
  }

  /** Returns the value of the ASCII digit or letter, or -1 when it is neither. */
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

  /** Converts a BigInteger to the nearest double, with ties resolved to even. */
  public static double bigIntegerToDouble(BigInteger value) {
    int bitLength = value.bitLength();
    if (bitLength <= 53) {
      return value.doubleValue();
    }
    int shift = bitLength - 53;
    BigInteger high = value.shiftRight(shift);
    BigInteger lowBits = value.subtract(high.shiftLeft(shift));
    boolean roundBit = lowBits.testBit(shift - 1);
    boolean sticky = lowBits.clearBit(shift - 1).signum() != 0;
    if (roundBit && (!sticky || high.testBit(0))) {
      high = high.add(BigInteger.ONE);
      if (high.bitLength() > 53) {
        high = high.shiftRight(1);
        shift++;
      }
    }
    double result = high.doubleValue() * Math.pow(2, shift);
    if (result == Double.POSITIVE_INFINITY) {
      return Double.POSITIVE_INFINITY;
    }
    return result;
  }
}
