package org.formulajs.js;

import java.math.BigDecimal;
import java.math.RoundingMode;

/**
 * {@code Number.prototype.toLocaleString} with the US dollar currency style in the default locale, which is what the
 * DOLLAR function uses. Values are rounded half away from zero on their shortest decimal representation, which is how
 * the internationalisation library rounds doubles.
 */
public final class CurrencyFormat {
  private CurrencyFormat() {}

  /** Formats a number as US dollars with a fixed number of fraction digits. */
  public static String dollars(double value, double minimumFractionDigits, double maximumFractionDigits) {
    int min = digitOption(minimumFractionDigits, "minimumFractionDigits");
    int max = digitOption(maximumFractionDigits, "maximumFractionDigits");
    boolean negative = value < 0 || (value == 0 && Double.doubleToRawLongBits(value) != 0);
    String body;
    if (Double.isNaN(value)) {
      body = "NaN";
    } else if (Double.isInfinite(value)) {
      body = "\u221e";
    } else {
      body = digits(Math.abs(value), min, max);
    }
    return (negative ? "-$" : "$") + body;
  }

  private static int digitOption(double value, String name) {
    if (Double.isNaN(value) || value < 0 || value > 100) {
      throw JSException.rangeError(name + " value is out of range.");
    }
    return (int) Math.floor(value);
  }

  private static String digits(double magnitude, int min, int max) {
    BigDecimal decimal = new BigDecimal(JSNumber.toStr(magnitude));
    BigDecimal rounded = decimal.setScale(max, RoundingMode.HALF_UP).stripTrailingZeros();
    if (rounded.scale() < min) {
      rounded = rounded.setScale(min);
    }
    if (rounded.scale() < 0) {
      rounded = rounded.setScale(0);
    }
    String plain = rounded.toPlainString();
    int dot = plain.indexOf('.');
    String integer = dot < 0 ? plain : plain.substring(0, dot);
    String fraction = dot < 0 ? "" : plain.substring(dot);
    StringBuilder grouped = new StringBuilder();
    int count = 0;
    for (int i = integer.length() - 1; i >= 0; i--) {
      grouped.append(integer.charAt(i));
      if (++count % 3 == 0 && i > 0) {
        grouped.append(',');
      }
    }
    return grouped.reverse() + fraction;
  }
}
