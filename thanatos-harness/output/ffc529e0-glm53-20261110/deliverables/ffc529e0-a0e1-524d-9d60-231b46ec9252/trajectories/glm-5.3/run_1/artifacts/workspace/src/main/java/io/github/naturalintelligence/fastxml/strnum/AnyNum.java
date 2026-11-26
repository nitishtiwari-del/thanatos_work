// SPDX-License-Identifier: MIT
// Copyright (c) Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
// Ported from anynum (github.com/NaturalIntelligence/anynum), MIT licensed.

package io.github.naturalintelligence.fastxml.strnum;

/**
 * Normalizes the Unicode decimal digits of a string to ASCII, and the Unicode minus
 * signs to the ASCII hyphen, leaving every other character as it is.
 */
final class AnyNum {

  /** The Unicode minus and hyphen characters a numeric sign may be written with. */
  private static final int[] MINUS = {0x2212, 0xFF0D, 0xFE63};

  private AnyNum() {
  }

  /** Returns the string with its Unicode digits and minus signs normalized. */
  static String normalize(String str) {
    if (str == null) {
      return str;
    }
    int length = str.length();
    if (length == 0) {
      return str;
    }
    int firstHit = -1;
    for (int i = 0; i < length; i++) {
      if (needsConversion(str, i)) {
        firstHit = i;
        break;
      }
    }
    if (firstHit == -1) {
      return str;
    }
    StringBuilder sb = new StringBuilder(length + 8);
    sb.append(str, 0, firstHit);
    for (int i = firstHit; i < length; i++) {
      char unit = str.charAt(i);
      if ((unit >= '0' && unit <= '9') || unit == '-') {
        sb.append(unit);
        continue;
      }
      if (isMinus(unit)) {
        sb.append('-');
        continue;
      }
      if (Character.isHighSurrogate(unit) && i + 1 < length) {
        char low = str.charAt(i + 1);
        if (Character.isLowSurrogate(low)) {
          int codePoint = Character.toCodePoint(unit, low);
          int digit = digitValue(codePoint);
          if (digit >= 0) {
            sb.append((char) ('0' + digit));
            i++;
            continue;
          }
        }
        sb.append(unit);
        continue;
      }
      int digit = digitValue(unit);
      if (digit >= 0) {
        sb.append((char) ('0' + digit));
        continue;
      }
      sb.append(unit);
    }
    return sb.toString();
  }

  /** Returns true when the code unit at the position needs normalizing. */
  private static boolean needsConversion(String str, int i) {
    char unit = str.charAt(i);
    if ((unit >= '0' && unit <= '9') || unit == '-') {
      return false;
    }
    if (isMinus(unit)) {
      return true;
    }
    if (Character.isHighSurrogate(unit) && i + 1 < str.length()) {
      char low = str.charAt(i + 1);
      if (Character.isLowSurrogate(low)) {
        return digitValue(Character.toCodePoint(unit, low)) >= 0;
      }
      return false;
    }
    return digitValue(unit) >= 0;
  }

  /** Returns true when the code unit is one of the Unicode minus signs. */
  private static boolean isMinus(char unit) {
    for (int minus : MINUS) {
      if (minus == unit) {
        return true;
      }
    }
    return false;
  }

  /** Returns the decimal digit value of the code point, or -1 when it has none. */
  private static int digitValue(int codePoint) {
    if (Character.getType(codePoint) != Character.DECIMAL_DIGIT_NUMBER) {
      return -1;
    }
    int value = Character.getNumericValue(codePoint);
    return value >= 0 && value <= 9 ? value : -1;
  }
}
