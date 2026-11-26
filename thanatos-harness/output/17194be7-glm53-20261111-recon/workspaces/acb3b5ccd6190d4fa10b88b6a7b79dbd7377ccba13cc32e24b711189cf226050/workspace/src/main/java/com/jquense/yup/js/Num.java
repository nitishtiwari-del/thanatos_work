// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.math.BigDecimal;
import java.math.BigInteger;
import java.math.MathContext;
import java.math.RoundingMode;

/**
 * ECMAScript number semantics: the decimal printing of a double ({@code Number::toString} radix 10) and the
 * parsing of numbers from strings ({@code ToNumber}, {@code parseFloat}, {@code parseInt}).
 */
public final class Num {
  private Num() {}

  /** Number::toString(x, 10). */
  public static String toString(double m) {
    if (m != m) {
      return "NaN";
    }
    if (m == 0) {
      // Number::toString of negative zero is "0"; only Object.is and the tags distinguish it.
      return "0";
    }
    if (m < 0) {
      return "-" + toString(-m);
    }
    if (m == Double.POSITIVE_INFINITY) {
      return "Infinity";
    }
    // Fast path for exact small integers.
    if (m < 1e15) {
      long asLong = (long) m;
      if (asLong == m) {
        return Long.toString(asLong);
      }
    }
    return format(m);
  }

  private static String format(double m) {
    BigDecimal exact = new BigDecimal(m);
    for (int digits = 1; digits <= 17; digits++) {
      BigDecimal candidate = exact.round(new MathContext(digits, RoundingMode.HALF_EVEN));
      if (candidate.doubleValue() == m) {
        return layout(candidate);
      }
    }
    return layout(exact.stripTrailingZeros());
  }

  /** Lays out the significant digits of a positive decimal value per the ECMAScript rules. */
  private static String layout(BigDecimal value) {
    String digits = value.abs().unscaledValue().toString();
    int k = digits.length();
    int n = k - value.scale();
    if (k <= n && n <= 21) {
      return digits + "0".repeat(n - k);
    }
    if (0 < n && n <= 21) {
      return digits.substring(0, n) + "." + digits.substring(n);
    }
    if (-6 < n && n <= 0) {
      return "0." + "0".repeat(-n) + digits;
    }
    StringBuilder sb = new StringBuilder();
    sb.append(digits.charAt(0));
    if (k > 1) {
      sb.append('.').append(digits, 1, k);
    }
    sb.append('e');
    int exp = n - 1;
    if (exp >= 0) {
      sb.append('+');
    }
    sb.append(exp);
    return sb.toString();
  }

  /** Math.round: half away toward positive infinity, with negative zero kept. */
  public static double mathRound(double value) {
    if (Double.isNaN(value)) {
      return Double.NaN;
    }
    if (value == 0.0 || Double.isInfinite(value)) {
      return value;
    }
    if (value < 0.0 && value >= -0.5) {
      return -0.0;
    }
    return Math.floor(value + 0.5);
  }

  /** ToNumber(string): the StringNumericLiteral grammar, with surrounding whitespace allowed. */
  public static double toNumber(String s) {
    String t = Strings.trim(s);
    if (t.isEmpty()) {
      return 0;
    }
    int i = 0;
    int n = t.length();
    boolean negative = false;
    char c = t.charAt(0);
    if (c == '+' || c == '-') {
      negative = c == '-';
      i = 1;
    }
    if (i >= n) {
      return Double.NaN;
    }
    if (t.regionMatches(i, "Infinity", 0, 8)) {
      if (i + 8 == n) {
        return negative ? Double.NEGATIVE_INFINITY : Double.POSITIVE_INFINITY;
      }
      return Double.NaN;
    }
    if (i + 1 < n && t.charAt(i) == '0') {
      char kind = t.charAt(i + 1);
      if ((kind == 'x' || kind == 'X') && i + 2 < n) {
        return signedParse(t.substring(i + 2), 16, negative);
      }
      if ((kind == 'o' || kind == 'O') && i + 2 < n) {
        return signedParse(t.substring(i + 2), 8, negative);
      }
      if ((kind == 'b' || kind == 'B') && i + 2 < n) {
        return signedParse(t.substring(i + 2), 2, negative);
      }
    }
    return parseDecimal(t, i, n, true, negative);
  }

  /** parseFloat(string): the longest StrDecimalLiteral prefix, without radix prefixes. */
  public static double parseFloat(String s) {
    String t = Strings.trim(s);
    int n = t.length();
    int i = 0;
    boolean negative = false;
    if (i < n && (t.charAt(i) == '+' || t.charAt(i) == '-')) {
      negative = t.charAt(i) == '-';
      i++;
    }
    if (t.regionMatches(i, "Infinity", 0, 8)) {
      return negative ? Double.NEGATIVE_INFINITY : Double.POSITIVE_INFINITY;
    }
    return parseDecimal(t, i, n, false, negative);
  }

  /**
   * Parses the decimal part of a string from {@code from}; when {@code whole} the rest of the string must parse
   * as well, otherwise the longest valid prefix is taken.
   */
  private static double parseDecimal(String t, int from, int n, boolean whole, boolean negative) {
    int i = from;
    int intDigits = 0;
    while (i < n && t.charAt(i) >= '0' && t.charAt(i) <= '9') {
      i++;
      intDigits++;
    }
    int fracDigits = 0;
    if (i < n && t.charAt(i) == '.') {
      i++;
      while (i < n && t.charAt(i) >= '0' && t.charAt(i) <= '9') {
        i++;
        fracDigits++;
      }
    }
    if (intDigits == 0 && fracDigits == 0) {
      return Double.NaN;
    }
    int numberEnd = i;
    if (i < n && (t.charAt(i) == 'e' || t.charAt(i) == 'E')) {
      int expScan = i + 1;
      if (expScan < n && (t.charAt(expScan) == '+' || t.charAt(expScan) == '-')) {
        expScan++;
      }
      int expDigits = 0;
      while (expScan < n && t.charAt(expScan) >= '0' && t.charAt(expScan) <= '9') {
        expScan++;
        expDigits++;
      }
      if (expDigits > 0) {
        numberEnd = expScan;
      }
    }
    if (whole && numberEnd != n) {
      return Double.NaN;
    }
    double parsed = Double.parseDouble(t.substring(from, numberEnd));
    return negative ? -parsed : parsed;
  }

  private static double signedParse(String digits, int radix, boolean negative) {
    for (int i = 0; i < digits.length(); i++) {
      if (Character.digit(digits.charAt(i), radix) < 0) {
        return Double.NaN;
      }
    }
    double value = new BigDecimal(new BigInteger(digits, radix)).doubleValue();
    return negative ? -value : value;
  }

  /** parseInt(string, 10). */
  public static double parseInt10(String s) {
    String t = Strings.trim(s);
    int n = t.length();
    int i = 0;
    boolean negative = false;
    if (i < n && (t.charAt(i) == '+' || t.charAt(i) == '-')) {
      negative = t.charAt(i) == '-';
      i++;
    }
    int digits = 0;
    long value = 0;
    while (i < n && t.charAt(i) >= '0' && t.charAt(i) <= '9') {
      value = value * 10 + (t.charAt(i) - '0');
      i++;
      digits++;
    }
    if (digits == 0) {
      return Double.NaN;
    }
    return negative ? -value : value;
  }

  /** True when the double is an integer-valued, exactly representable number. */
  public static boolean isInteger(double m) {
    return m == Math.floor(m) && !Double.isInfinite(m);
  }

  /** True when the double is a safe integer. */
  public static boolean isSafeInteger(double m) {
    return isInteger(m) && Math.abs(m) <= 9007199254740991d;
  }
}
