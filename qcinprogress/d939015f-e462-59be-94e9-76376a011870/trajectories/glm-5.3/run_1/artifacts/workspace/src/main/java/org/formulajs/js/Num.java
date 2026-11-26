package org.formulajs.js;

import java.math.BigDecimal;
import java.math.BigInteger;
import java.math.RoundingMode;

/**
 * ECMAScript number formatting and parsing, the way V8 computes it: {@code Number::toString},
 * {@code Number.prototype.toString(radix)}, {@code Number.prototype.toFixed},
 * {@code StringToNumber}, {@code parseInt} and {@code parseFloat}.
 */
public final class Num {
  private Num() {}

  private static final char[] DIGITS = "0123456789abcdefghijklmnopqrstuvwxyz".toCharArray();

  // ---------------------------------------------------------------------------------------------
  // Number::toString(x) (radix 10)
  // ---------------------------------------------------------------------------------------------

  /**
   * ECMAScript's {@code Number::toString(x)} for radix 10: the fewest digits that still read back
   * as the same double, the closest of those, and the closer one still ties to even.
   */
  public static String toJsString(double value) {
    if (Double.isNaN(value)) {
      return "NaN";
    }
    if (value == 0) {
      return "0";
    }
    if (Double.isInfinite(value)) {
      return value < 0 ? "-Infinity" : "Infinity";
    }
    double magnitude = Math.abs(value);
    BigDecimal exact = new BigDecimal(magnitude);
    for (int k = 1; k <= 17; k++) {
      BigDecimal rounded = exact.round(new java.math.MathContext(k, RoundingMode.HALF_EVEN));
      if (rounded.doubleValue() == magnitude) {
        String digits = rounded.unscaledValue().toString();
        int point = digits.length() - rounded.scale();
        String formatted = formatDigits(digits, point);
        return value < 0 ? "-" + formatted : formatted;
      }
    }
    // Every double round-trips with 17 digits, so this is unreachable.
    String s = Double.toString(magnitude);
    int e = s.indexOf('E');
    String mantissa = e < 0 ? s : s.substring(0, e);
    int exp = e < 0 ? 0 : Integer.parseInt(s.substring(e + 1));
    int dot = mantissa.indexOf('.');
    String digits = dot < 0 ? mantissa : mantissa.substring(0, dot) + mantissa.substring(dot + 1);
    int point = (dot < 0 ? mantissa.length() : dot) + exp;
    String formatted = formatDigits(digits, point);
    return value < 0 ? "-" + formatted : formatted;
  }

  /** Formats {@code 0.digits * 10^point} per ECMAScript Number::toString. */
  private static String formatDigits(String digits, int point) {
    int k = digits.length();
    StringBuilder out = new StringBuilder();
    if (k <= point && point <= 21) {
      out.append(digits);
      for (int i = 0; i < point - k; i++) {
        out.append('0');
      }
      return out.toString();
    }
    if (0 < point && point <= 21) {
      out.append(digits, 0, point).append('.').append(digits, point, k);
      return out.toString();
    }
    if (-6 < point && point <= 0) {
      out.append("0.");
      for (int i = 0; i < -point; i++) {
        out.append('0');
      }
      out.append(digits);
      return out.toString();
    }
    int e = point - 1;
    out.append(digits.charAt(0));
    if (k > 1) {
      out.append('.').append(digits, 1, k);
    }
    out.append('e');
    if (e > 0) {
      out.append('+').append(e);
    } else {
      out.append(e);
    }
    return out.toString();
  }

  // ---------------------------------------------------------------------------------------------
  // Number.prototype.toFixed - v8::internal::DoubleToFixedCString
  // ---------------------------------------------------------------------------------------------

  /** ECMAScript's {@code Number.prototype.toFixed(f)} as V8 computes it (ties away from zero). */
  public static String toFixed(double value, int fractionDigits) {
    if (fractionDigits < 0 || fractionDigits > 100) {
      throw new JsException("RangeError", "toFixed() digits argument must be between 0 and 100");
    }
    if (Double.isNaN(value)) {
      return "NaN";
    }
    if (value <= -1e21 || value >= 1e21) {
      return toJsString(value);
    }
    if (value < 0) {
      return "-" + toFixed(-value, fractionDigits);
    }
    BigDecimal exact = new BigDecimal(value).multiply(BigDecimal.TEN.pow(fractionDigits));
    BigInteger n = exact.setScale(0, RoundingMode.HALF_UP).toBigInteger();
    String digits = n.toString();
    int intLen = digits.length() - fractionDigits;
    if (intLen <= 0) {
      StringBuilder out = new StringBuilder("0");
      if (fractionDigits > 0) {
        out.append('.');
        out.append("0".repeat(-intLen));
        out.append(digits);
      }
      return out.toString();
    }
    if (fractionDigits == 0) {
      return digits;
    }
    return digits.substring(0, intLen) + "." + digits.substring(intLen);
  }

  // ---------------------------------------------------------------------------------------------
  // Number.prototype.toString(radix) - v8::internal::DoubleToRadixCString
  // ---------------------------------------------------------------------------------------------

  /** ECMAScript's {@code Number.prototype.toString(radix)} as V8 computes it. */
  /**
   * Number.prototype.toString(radix), with V8's RangeError for a radix outside 2 to 36 and the
   * default radix 10 of an undefined one.
   */
  public static String toStringRadix(Object value, Object radix) {
    if (radix instanceof org.formulajs.js.Undefined || radix == null) {
      return toJsString(value instanceof Double ? (Double) value : Js.toNumber(value));
    }
    double radixNumber = Js.toIntegerOrInfinity(Js.toNumber(radix));
    if (radixNumber < 2 || radixNumber > 36) {
      throw JsException.range("toString() radix argument must be between 2 and 36");
    }
    return toRadixString(
        value instanceof Double ? (Double) value : Js.toNumber(value), (int) radixNumber);
  }

  public static String toRadixString(double value, int radix) {
    if (Double.isNaN(value)) {
      return "NaN";
    }
    if (Double.isInfinite(value)) {
      return value < 0 ? "-Infinity" : "Infinity";
    }
    String sign = value < 0 ? "-" : "";
    double abs = Math.abs(value);
    double integer = Math.floor(abs);
    double fraction = abs - integer;
    long bits = Double.doubleToRawLongBits(abs);
    double delta = 0.5 * (Double.longBitsToDouble(bits + 1) - abs);
    double min = Double.longBitsToDouble(1);
    if (delta <= min) {
      delta = min;
    }
    if (delta <= fraction) {
      return sign + fractionDigits(integer, fraction, delta, radix);
    }
    return sign + integerDigits(integer, radix);
  }

  private static String fractionDigits(double integer, double fraction, double delta, int radix) {
    StringBuilder frac = new StringBuilder();
    double d = fraction;
    double del = delta;
    boolean roundUp = false;
    while (true) {
      d *= radix;
      del *= radix;
      int digit = (int) d;
      frac.append(DIGITS[digit]);
      d -= digit;
      boolean half = d > 0.5 || (d == 0.5 && (digit & 1) != 0);
      if (half && del + d > 1.0) {
        roundUp = true;
        break;
      }
      if (!(del <= d)) {
        break;
      }
    }
    if (roundUp) {
      char[] chars = frac.toString().toCharArray();
      int i = chars.length - 1;
      while (i >= 0) {
        int v = Character.digit(chars[i], 36) + 1;
        if (v < radix) {
          chars[i] = DIGITS[v];
          break;
        }
        chars[i] = '0';
        i--;
      }
      frac.setLength(0);
      frac.append(chars);
      if (i < 0) {
        return integerDigits(integer + 1.0, radix) + "." + frac;
      }
    }
    int end = frac.length();
    while (end > 0 && frac.charAt(end - 1) == '0') {
      end--;
    }
    StringBuilder out = new StringBuilder(integerDigits(integer, radix));
    if (end > 0) {
      out.append('.').append(frac, 0, end);
    }
    return out.toString();
  }

  /** The integer part digits of V8's DoubleToRadixCString. */
  private static String integerDigits(double integer, int radix) {
    int zeros = 0;
    double d = integer / radix;
    while (expField(d) > 1075) {
      zeros++;
      integer = d;
      d = integer / radix;
    }
    StringBuilder digits = new StringBuilder();
    if (integer == 0) {
      digits.append('0');
    } else {
      while (true) {
        double m = integer % radix;
        integer = (integer - m) / radix;
        digits.append(DIGITS[(int) m]);
        if (integer <= 0) {
          break;
        }
      }
    }
    return digits.reverse() + "0".repeat(zeros);
  }

  private static int expField(double d) {
    return (int) (Double.doubleToRawLongBits(d) >>> 52) & 0x7ff;
  }

  // ---------------------------------------------------------------------------------------------
  // StringToNumber, parseFloat, parseInt
  // ---------------------------------------------------------------------------------------------

  /** ECMAScript's {@code StringToNumber}. */
  public static double stringToNumber(String s) {
    s = Str.trimString(s);
    if (s.isEmpty()) {
      return 0.0;
    }
    int i = 0;
    char c0 = s.charAt(0);
    if (c0 == '+' || c0 == '-') {
      i = 1;
      if (s.length() == 1) {
        return Double.NaN;
      }
    }
    if (s.length() - i == 8 && s.startsWith("Infinity", i)) {
      return c0 == '-' ? Double.NEGATIVE_INFINITY : Double.POSITIVE_INFINITY;
    }
    if (i + 1 < s.length() && s.charAt(i) == '0' && s.length() > i + 1) {
      char c = s.charAt(i + 1);
      if (c == 'x' || c == 'X') {
        return signOf(s) * parseRadix(s, i + 2, 16);
      }
      if (c == 'o' || c == 'O') {
        return signOf(s) * parseRadix(s, i + 2, 8);
      }
      if (c == 'b' || c == 'B') {
        return signOf(s) * parseRadix(s, i + 2, 2);
      }
    }
    return decimalValue(s);
  }

  private static double signOf(String s) {
    return s.charAt(0) == '-' ? -1 : 1;
  }

  /**
   * The value of a string that is exactly a decimal literal (with an optional sign, no hex), or
   * NaN. The string is already trimmed.
   */
  private static double decimalValue(String s) {
    int i = 0;
    int sign = 1;
    char c0 = s.charAt(0);
    if (c0 == '+' || c0 == '-') {
      if (c0 == '-') {
        sign = -1;
      }
      i = 1;
      if (s.length() == 1) {
        return Double.NaN;
      }
    }
    if (s.length() - i == 8 && s.startsWith("Infinity", i)) {
      return sign > 0 ? Double.POSITIVE_INFINITY : Double.NEGATIVE_INFINITY;
    }
    int mantissaEnd = i;
    while (mantissaEnd < s.length() && isDigit(s.charAt(mantissaEnd))) {
      mantissaEnd++;
    }
    boolean hasInt = mantissaEnd > i;
    int fractionEnd = mantissaEnd;
    if (fractionEnd < s.length() && s.charAt(fractionEnd) == '.') {
      fractionEnd++;
      while (fractionEnd < s.length() && isDigit(s.charAt(fractionEnd))) {
        fractionEnd++;
      }
      if (fractionEnd == mantissaEnd + 1 && !hasInt) {
        return Double.NaN;
      }
    }
    if (!hasInt && fractionEnd == mantissaEnd) {
      return Double.NaN;
    }
    int end = fractionEnd;
    if (end < s.length() && (s.charAt(end) == 'e' || s.charAt(end) == 'E')) {
      int expStart = end + 1;
      int expEnd = expStart;
      if (expEnd < s.length() && (s.charAt(expEnd) == '+' || s.charAt(expEnd) == '-')) {
        expEnd++;
      }
      int expDigits = expEnd;
      while (expDigits < s.length() && isDigit(s.charAt(expDigits))) {
        expDigits++;
      }
      if (expDigits == expEnd) {
        return Double.NaN;
      }
      end = expDigits;
    }
    if (end != s.length()) {
      return Double.NaN;
    }
    return sign * Double.parseDouble(s.substring(i));
  }

  private static boolean isDigit(char c) {
    return c >= '0' && c <= '9';
  }

  private static double parseRadix(String s, int from, int radix) {
    int end = from;
    while (end < s.length() && Character.digit(s.charAt(end), radix) >= 0) {
      end++;
    }
    if (end == from || end != s.length()) {
      return Double.NaN;
    }
    return new BigInteger(s.substring(from, end), radix).doubleValue();
  }

  /** ECMAScript's {@code parseFloat} (the longest valid decimal prefix). */
  public static double parseFloat(String s) {
    s = Str.trimString(s);
    for (int len = s.length(); len >= 1; len--) {
      double v = decimalValue(s.substring(0, len));
      if (!Double.isNaN(v)) {
        return v;
      }
    }
    return Double.NaN;
  }

  /** ECMAScript's {@code parseInt(string, radix)}: the mathematical value, rounded to double. */
  public static double parseInt(String s, double radixValue) {
    s = Str.trimString(s);
    int i = 0;
    int sign = 1;
    if (i < s.length() && (s.charAt(i) == '+' || s.charAt(i) == '-')) {
      if (s.charAt(i) == '-') {
        sign = -1;
      }
      i++;
    }
    int radix = Js.toInt32(radixValue);
    boolean stripPrefix = radix == 0 || radix == 16;
    if (radix != 0 && (radix < 2 || radix > 36)) {
      return Double.NaN;
    }
    if (stripPrefix && i + 1 < s.length() && s.charAt(i) == '0'
        && (s.charAt(i + 1) == 'x' || s.charAt(i + 1) == 'X')) {
      i += 2;
      radix = 16;
    }
    if (radix == 0) {
      radix = 10;
    }
    int end = i;
    while (end < s.length() && Character.digit(s.charAt(end), radix) >= 0) {
      end++;
    }
    if (end == i) {
      return Double.NaN;
    }
    return sign * new BigInteger(s.substring(i, end), radix).doubleValue();
  }
}
