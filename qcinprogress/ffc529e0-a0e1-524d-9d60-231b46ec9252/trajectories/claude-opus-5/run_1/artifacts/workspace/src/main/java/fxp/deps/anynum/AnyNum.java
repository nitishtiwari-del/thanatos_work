/*
 * SPDX-License-Identifier: MIT
 *
 * Ported from the anynum package (https://www.npmjs.com/package/anynum), a runtime dependency of
 * fast-xml-parser.
 */
package fxp.deps.anynum;

import java.util.HashMap;
import java.util.Map;
import java.util.Set;

/**
 * Normalizes the Unicode decimal digits of a string to ASCII digits.
 *
 * <p>Every Unicode script whose digits form ten consecutive code points is covered; the minus
 * sign variants a human or a locale formatter would use are normalized to {@code -} as well,
 * while dashes used as punctuation are left alone.</p>
 */
public final class AnyNum {

  /** Code points of the digit zero of every script the package knows. */
  private static final int[] SCRIPT_ZEROS = {
      0x0030,
      0x0660, 0x06f0,
      0x0966, 0x09e6, 0x0a66, 0x0ae6, 0x0b66, 0x0be6, 0x0c66, 0x0ce6, 0x0d66, 0x0de6,
      0x0e50, 0x0ed0, 0x0f20, 0x1040, 0x1090, 0x17e0, 0x1810, 0x1946, 0x19d0, 0x1a80, 0x1a90,
      0x1b50, 0x1bb0, 0x1c40, 0x1c50,
      0xff10,
      0x1d7ce, 0x1d7d8, 0x1d7e2, 0x1d7ec, 0x1d7f6,
      0x104a0, 0x10d30, 0x11066, 0x110f0, 0x11136, 0x111d0, 0x112f0, 0x11450, 0x114d0, 0x11650,
      0x116c0, 0x11730, 0x118e0, 0x11950, 0x11bf0, 0x11c50, 0x11d50, 0x11da0, 0x11f50, 0x16a60,
      0x16ac0, 0x16b50, 0x1e140, 0x1e2f0, 0x1e4f0, 0x1e950, 0x1fbf0,
  };

  private static final int NOT_DIGIT = 0xff;
  private static final int TABLE_OFFSET = 0x0660;
  private static final int TABLE_SIZE = 0xffff - TABLE_OFFSET + 1;

  /** Digit value of every code unit from {@code U+0660} to {@code U+FFFF}. */
  private static final byte[] TABLE = buildTable();

  /** Digit value of every digit code point above {@code U+FFFF}. */
  private static final Map<Integer, Integer> HIGH_MAP = buildHighMap();

  /** Minus sign variants worth normalizing in a numeric context. */
  private static final Set<Integer> MINUS_SET = Set.of(0x2212, 0xff0d, 0xfe63);

  private static final char CHAR_0 = '0';
  private static final char CHAR_9 = '9';
  private static final char CHAR_MINUS = '-';

  private AnyNum() {
  }

  private static byte[] buildTable() {
    byte[] table = new byte[TABLE_SIZE];
    java.util.Arrays.fill(table, (byte) NOT_DIGIT);
    for (int zero : SCRIPT_ZEROS) {
      for (int digit = 0; digit < 10; digit++) {
        int codePoint = zero + digit;
        if (codePoint <= 0xffff && codePoint >= TABLE_OFFSET) {
          table[codePoint - TABLE_OFFSET] = (byte) digit;
        }
      }
    }
    return table;
  }

  private static Map<Integer, Integer> buildHighMap() {
    Map<Integer, Integer> high = new HashMap<>();
    for (int zero : SCRIPT_ZEROS) {
      for (int digit = 0; digit < 10; digit++) {
        int codePoint = zero + digit;
        if (codePoint > 0xffff) {
          high.put(codePoint, digit);
        }
      }
    }
    return Map.copyOf(high);
  }

  /**
   * Normalizes the Unicode digits and minus signs of a string.
   *
   * @param text the string
   * @return the normalized string, or the string itself when it holds nothing to normalize
   */
  public static String normalize(String text) {
    int length = text.length();
    if (length == 0) {
      return text;
    }
    int firstHit = findFirstHit(text, length);
    if (firstHit < 0) {
      return text;
    }
    StringBuilder result = new StringBuilder(length);
    result.append(text, 0, firstHit);
    for (int i = firstHit; i < length; i++) {
      char c = text.charAt(i);
      if ((c >= CHAR_0 && c <= CHAR_9) || c == CHAR_MINUS) {
        result.append(c);
        continue;
      }
      if (c < TABLE_OFFSET) {
        result.append(MINUS_SET.contains((int) c) ? '-' : c);
        continue;
      }
      if (c >= 0xd800 && c <= 0xdbff) {
        if (i + 1 < length) {
          char low = text.charAt(i + 1);
          if (low >= 0xdc00 && low <= 0xdfff) {
            int codePoint = 0x10000 + ((c - 0xd800) << 10) + (low - 0xdc00);
            Integer digit = HIGH_MAP.get(codePoint);
            if (digit != null) {
              result.append((char) (digit + '0'));
              i++;
              continue;
            }
          }
        }
        result.append(c);
        continue;
      }
      if (MINUS_SET.contains((int) c)) {
        result.append('-');
        continue;
      }
      int digit = TABLE[c - TABLE_OFFSET] & 0xff;
      result.append(digit != NOT_DIGIT ? (char) (digit + '0') : c);
    }
    return result.toString();
  }

  private static int findFirstHit(String text, int length) {
    for (int i = 0; i < length; i++) {
      char c = text.charAt(i);
      if ((c >= CHAR_0 && c <= CHAR_9) || c == CHAR_MINUS) {
        continue;
      }
      if (c < TABLE_OFFSET) {
        if (MINUS_SET.contains((int) c)) {
          return i;
        }
        continue;
      }
      if (c >= 0xd800 && c <= 0xdbff) {
        if (i + 1 < length) {
          char low = text.charAt(i + 1);
          if (low >= 0xdc00 && low <= 0xdfff) {
            int codePoint = 0x10000 + ((c - 0xd800) << 10) + (low - 0xdc00);
            if (HIGH_MAP.containsKey(codePoint)) {
              return i;
            }
          }
        }
        continue;
      }
      if ((TABLE[c - TABLE_OFFSET] & 0xff) != NOT_DIGIT || MINUS_SET.contains((int) c)) {
        return i;
      }
    }
    return -1;
  }
}
