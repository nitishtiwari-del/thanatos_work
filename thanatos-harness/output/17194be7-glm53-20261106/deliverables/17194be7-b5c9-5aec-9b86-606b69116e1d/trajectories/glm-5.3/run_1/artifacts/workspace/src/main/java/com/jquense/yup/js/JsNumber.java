// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.math.BigDecimal;
import java.math.MathContext;
import java.math.RoundingMode;

/** Numbers: printed and parsed by the ECMAScript rules. */
public final class JsNumber {
  private JsNumber() {}

  // -------------------------------------------------------------------------------------------------------------------
  // Printing

  /** Number.prototype.toString() with radix 10. */
  public static String toString(double value) {
    if (value != value) return "NaN";
    if (value == 0.0) return "0";
    if (value == Double.POSITIVE_INFINITY) return "Infinity";
    if (value == Double.NEGATIVE_INFINITY) return "-Infinity";

    boolean negative = value < 0;
    double magnitude = negative ? -value : value;
    // The shortest digits that read back as this value, as the runtime picks them.
    Digits shortest = shortestDigits(magnitude);
    String digits = shortest.digits();
    int k = digits.length();
    int n = shortest.point();

    StringBuilder sb = new StringBuilder();
    if (negative) sb.append('-');
    if (n > 21) {
      sb.append(digits, 0, 1);
      if (k > 1) {
        sb.append('.').append(digits, 1, k);
      }
      sb.append('e').append(n - 1 >= 0 ? '+' : '-').append(Math.abs(n - 1));
    } else if (n > 0) {
      if (k <= n) {
        sb.append(digits);
        sb.append("0".repeat(n - k));
      } else {
        sb.append(digits, 0, n).append('.').append(digits, n, k);
      }
    } else if (n > -6) {
      sb.append("0.");
      sb.append("0".repeat(-n)).append(digits);
    } else {
      sb.append(digits, 0, 1);
      if (k > 1) {
        sb.append('.').append(digits, 1, k);
      }
      sb.append('e').append(n - 1 >= 0 ? '+' : '-').append(Math.abs(n - 1));
    }
    return sb.toString();
  }

  /** The digits of a shortest decimal, with the position of the decimal point. */
  private record Digits(String digits, int point) {}

  /**
   * The shortest decimal that reads back as the value: the fewest digits, and among those the
   * closest, with an even last digit breaking a tie. The digits come back as an integer, with the
   * position of the decimal point beside them.
   */
  private static Digits shortestDigits(double value) {
    BigDecimal exact = new BigDecimal(value);
    // The decimal exponent of the value's leading digit: 10^e <= value < 10^(e+1). A BigDecimal is
    // unscaled x 10^-scale, so its leading digit sits that many places up.
    int e = exact.precision() - 1 - exact.scale();
    for (int length = 1; length <= 17; length++) {
      BigDecimal unit = BigDecimal.ONE.scaleByPowerOfTen(e - length + 1);
      BigDecimal central = exact.round(new MathContext(length, RoundingMode.HALF_EVEN));
      String best = null;
      BigDecimal bestDistance = null;
      int bestLast = 0;
      for (int offset = -1; offset <= 1; offset++) {
        BigDecimal candidate = central.add(unit.multiply(BigDecimal.valueOf(offset)));
        if (candidate.signum() <= 0) continue;
        String digits = candidate.movePointRight(length - 1 - e).abs().toBigInteger().toString();
        // The candidate must read back as the value it stands for.
        double read;
        try {
          read = Double.parseDouble(digits + "E" + (e - length + 1));
        } catch (NumberFormatException ignored) {
          continue;
        }
        if (read != value) continue;
        BigDecimal distance = candidate.subtract(exact).abs();
        int last = digits.charAt(digits.length() - 1) - '0';
        boolean better =
            best == null
                || distance.compareTo(bestDistance) < 0
                || (distance.compareTo(bestDistance) == 0 && last % 2 == 0 && bestLast % 2 != 0);
        if (better) {
          best = digits;
          bestDistance = distance;
          bestLast = last;
        }
      }
      if (best != null) {
        // The digits' trailing zeros are not significant digits at all, but they still hold the
        // decimal point in place.
        int point = best.length() + (e - length + 1);
        int significant = best.length();
        while (significant > 1 && best.charAt(significant - 1) == '0') significant--;
        return new Digits(best.substring(0, significant), point);
      }
    }
    throw new IllegalStateException("no decimal reads back as " + value);
  }

  /** ToIntegerOrInfinity, truncating toward zero. */
  public static double trunc(double value) {
    if (value != value || value == Double.POSITIVE_INFINITY || value == Double.NEGATIVE_INFINITY) {
      return value;
    }
    return value < 0 ? Math.ceil(value) : Math.floor(value);
  }

  /** Math.round: half away toward +Infinity. */
  public static double round(double value) {
    if (value != value || Double.isInfinite(value)) return value;
    double floor = Math.floor(value);
    double diff = value - floor;
    if (diff < 0.5) return floor == 0.0 && value < 0 ? -0.0 : floor;
    if (diff > 0.5) return floor + 1;
    return floor + 1;
  }

  /** ToInt32. */
  public static int toInt32(double value) {
    if (value != value || Double.isInfinite(value)) return 0;
    // The modulo of the exact mathematical value, which doubles beyond 2^53 already are.
    java.math.BigInteger bits = new java.math.BigDecimal(value).toBigInteger();
    java.math.BigInteger[] div = bits.divideAndRemainder(java.math.BigInteger.TWO.pow(32));
    long mod = div[1].longValue();
    if (mod >= 0x80000000L) return (int) (mod - 0x100000000L);
    return (int) mod;
  }

  /** Number.isInteger. */
  public static boolean isInteger(Object value) {
    if (!(value instanceof Double d)) return false;
    double number = d.doubleValue();
    return number == number && !Double.isInfinite(number) && number == Math.rint(number);
  }

  // -------------------------------------------------------------------------------------------------------------------
  // Parsing

  /** ToNumber applied to a string. */
  public static double toNumber(String input) {
    String s = JsString.trim(input);
    if (s.isEmpty()) return 0.0;
    // A radix prefix is only valid without a sign.
    if (s.length() > 1 && s.charAt(0) == '0') {
      char c = s.charAt(1);
      int radix = c == 'x' || c == 'X' ? 16 : c == 'o' || c == 'O' ? 8 : c == 'b' || c == 'B' ? 2 : 0;
      if (radix != 0 && onlyRadixDigits(s, 2, radix)) {
        long parsed = 0;
        for (int i = 2; i < s.length(); i++) {
          int digit = Character.digit(s.charAt(i), radix);
          if (parsed <= 0x7FFFFFFFFFFFFL) parsed = parsed * radix + digit;
        }
        return parsed;
      }
    }
    int sign = 1;
    int index = 0;
    if (s.charAt(0) == '+' || s.charAt(0) == '-') {
      sign = s.charAt(0) == '-' ? -1 : 1;
      index = 1;
    }
    if (s.regionMatches(index, "Infinity", 0, 8) && index + 8 == s.length()) {
      return sign * Double.POSITIVE_INFINITY;
    }
    Double decimal = parseDecimal(s.substring(index));
    if (decimal == null) return Double.NaN;
    return sign * decimal;
  }

  private static boolean onlyRadixDigits(String s, int from, int radix) {
    if (from >= s.length()) return false;
    for (int i = from; i < s.length(); i++) {
      if (Character.digit(s.charAt(i), radix) < 0) return false;
    }
    return true;
  }

  /**
   * A decimal literal: [+-]? (Digits [. Digits?] | . Digits) ([eE] [+-]? Digits)?, consuming the
   * whole string.
   */
  public static Double parseDecimal(String s) {
    int[] end = {0};
    Double value = parseDecimalPrefix(s, 0, end);
    if (value == null || end[0] != s.length()) return null;
    return value;
  }

  /**
   * parseFloat: the longest decimal literal at the start of the string, or NaN. Infinity counts too.
   */
  public static double parseFloat(String input) {
    String s = JsString.trimStart(input);
    int sign = 1;
    int index = 0;
    if (index < s.length() && (s.charAt(index) == '+' || s.charAt(index) == '-')) {
      sign = s.charAt(index) == '-' ? -1 : 1;
      index++;
    }
    if (s.regionMatches(index, "Infinity", 0, 8)) {
      return sign * Double.POSITIVE_INFINITY;
    }
    int[] end = {0};
    Double value = parseDecimalPrefix(s, index, end);
    if (value == null) return Double.NaN;
    return sign * value;
  }

  /** The value of the decimal literal starting at {@code from}, with its end offset in {@code end}. */
  private static Double parseDecimalPrefix(String s, int from, int[] end) {
    int index = from;
    int length = s.length();
    StringBuilder digits = new StringBuilder();
    boolean anyDigits = false;
    while (index < length && isDigit(s.charAt(index))) {
      digits.append(s.charAt(index));
      index++;
      anyDigits = true;
    }
    boolean anyFraction = false;
    int fractionDigits = 0;
    if (index < length && s.charAt(index) == '.') {
      int after = index + 1;
      while (after < length && isDigit(s.charAt(after))) {
        digits.append(s.charAt(after));
        after++;
        anyFraction = true;
        fractionDigits++;
      }
      if (!anyDigits && !anyFraction) return null;
      index = after;
    }
    if (!anyDigits && !anyFraction) return null;
    // The exponent, if any.
    int exponent = 0;
    int indexAfter = index;
    if (index < length && (s.charAt(index) == 'e' || s.charAt(index) == 'E')) {
      int expIndex = index + 1;
      boolean negative = false;
      if (expIndex < length && (s.charAt(expIndex) == '+' || s.charAt(expIndex) == '-')) {
        negative = s.charAt(expIndex) == '-';
        expIndex++;
      }
      int expStart = expIndex;
      long exp = 0;
      while (expIndex < length && isDigit(s.charAt(expIndex))) {
        exp = exp * 10 + (s.charAt(expIndex) - '0');
        if (exp > 100_000) exp = 100_001;
        expIndex++;
      }
      if (expIndex > expStart) {
        exponent = negative ? (int) -exp : (int) exp;
        indexAfter = expIndex;
      }
    }
    end[0] = indexAfter;
    if (digits.length() == 0) return 0.0;
    // digits E (exponent - fraction) is exactly the value of the literal, and parsing it keeps the
    // runtime's own rounding.
    String literal = digits + "E" + (exponent - fractionDigits);
    try {
      return Double.parseDouble(literal);
    } catch (NumberFormatException ignored) {
      // Very long digit strings: drop the digits that cannot change the rounded value.
      if (digits.length() > 800) {
        int extra = digits.length() - 800;
        return Double.parseDouble(digits.substring(0, 800) + "E" + (exponent + extra));
      }
      return digits.length() >= 309 ? Double.POSITIVE_INFINITY : 0.0;
    }
  }

  /** parseInt with the runtime's rules: whitespace, sign, radix prefixes and prefix parsing. */
  public static double parseInt(String input, int radix) {
    String s = JsString.trimStart(input);
    int index = 0;
    int sign = 1;
    if (index < s.length() && (s.charAt(index) == '+' || s.charAt(index) == '-')) {
      sign = s.charAt(index) == '-' ? -1 : 1;
      index++;
    }
    int r = (int) trunc(radix);
    boolean stripPrefix = r == 0 || r == 16;
    if (r == 0) r = 10;
    if (r < 2 || r > 36) return Double.NaN;
    if (stripPrefix
        && index + 1 < s.length()
        && s.charAt(index) == '0'
        && (s.charAt(index + 1) == 'x' || s.charAt(index + 1) == 'X')) {
      index += 2;
      r = 16;
    }
    long value = 0;
    boolean any = false;
    while (index < s.length()) {
      int digit = Character.digit(s.charAt(index), r);
      if (digit < 0) break;
      value = value * r + digit;
      if (value > 0x7FFFFFFFFFFFFFL) value = 0x7FFFFFFFFFFFFFL;
      any = true;
      index++;
    }
    if (!any) return Double.NaN;
    return sign * value;
  }

  private static boolean isDigit(char c) {
    return c >= '0' && c <= '9';
  }
}
