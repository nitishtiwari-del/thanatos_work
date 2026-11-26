package org.formulajs.js;

import java.text.Normalizer;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/**
 * {@code String.prototype.localeCompare} in the default locale of the command, which is the root collation: a three
 * level comparison that orders punctuation before digits and digits before letters, compares letters without regard to
 * accents or case first, then by accent, then by case.
 */
final class Collate {
  /** Characters in root collation order, the variable and digit groups before the letters. */
  private static final String ORDERED =
      "\t\n\u000b\f\r\u0085\u2028\u2029 \u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009"
      + "\u200a\u202f\u205f\u3000"
      + "_\u00ad-,;:!\u00a1?\u00bf.\u00b7'\"\u00ab\u00bb()[]{}\u00a7\u00b6@*/\\\u0026#%\u2030\u2020\u2021\u00b0"
      + "\u00a9\u00ae+\u00b1\u00f7\u00d7<=>\u00ac|\u00a6~\u00a4$\u00a2\u00a3\u00a5"
      + "0123456789";

  private static final Map<Integer, Integer> PRIMARY = new HashMap<>();
  private static final int VARIABLE_BASE = 0x0200;
  private static final int LETTER_BASE = 0x1000;
  private static final int SYMBOL_BASE = 0x0100;
  private static final int IMPLICIT_BASE = 0x100000;

  static {
    int weight = VARIABLE_BASE;
    for (int i = 0; i < ORDERED.length(); i++) {
      PRIMARY.put((int) ORDERED.charAt(i), weight++);
    }
    weight = LETTER_BASE;
    for (char c = 'a'; c <= 'z'; c++) {
      PRIMARY.put((int) c, weight);
      PRIMARY.put((int) Character.toUpperCase(c), weight);
      weight++;
    }
  }

  private Collate() {}

  /** The sign of the comparison, which is what {@code localeCompare} answers for the collations in use here. */
  static double compare(String a, String b) {
    if (a.equals(b)) {
      return 0;
    }
    Key keyA = key(a);
    Key keyB = key(b);
    int result = compareLevel(keyA.primary, keyB.primary);
    if (result == 0) {
      result = compareLevel(keyA.secondary, keyB.secondary);
    }
    if (result == 0) {
      result = compareLevel(keyA.tertiary, keyB.tertiary);
    }
    if (result == 0) {
      result = a.compareTo(b) < 0 ? -1 : a.compareTo(b) > 0 ? 1 : 0;
    }
    return result;
  }

  private static int compareLevel(List<Integer> a, List<Integer> b) {
    int size = Math.min(a.size(), b.size());
    for (int i = 0; i < size; i++) {
      int x = a.get(i);
      int y = b.get(i);
      if (x != y) {
        return x < y ? -1 : 1;
      }
    }
    return Integer.compare(a.size(), b.size());
  }

  private record Key(List<Integer> primary, List<Integer> secondary, List<Integer> tertiary) {}

  private static Key key(String text) {
    String decomposed = Normalizer.normalize(text, Normalizer.Form.NFD);
    List<Integer> primary = new ArrayList<>();
    List<Integer> secondary = new ArrayList<>();
    List<Integer> tertiary = new ArrayList<>();
    int i = 0;
    while (i < decomposed.length()) {
      int codePoint = decomposed.codePointAt(i);
      i += Character.charCount(codePoint);
      int type = Character.getType(codePoint);
      if (type == Character.NON_SPACING_MARK || type == Character.ENCLOSING_MARK
          || type == Character.COMBINING_SPACING_MARK) {
        secondary.add(0x100 + codePoint);
        continue;
      }
      String expansion = expansionOf(codePoint);
      if (expansion != null) {
        for (int k = 0; k < expansion.length(); k++) {
          primary.add(PRIMARY.get((int) expansion.charAt(k)));
          secondary.add(0x20);
          tertiary.add(0x0d);
        }
        continue;
      }
      Integer weight = PRIMARY.get(codePoint);
      if (weight == null) {
        if (type == Character.CONTROL || type == Character.FORMAT || type == Character.UNASSIGNED
            && codePoint < 0x100) {
          continue;
        }
        weight = switch (type) {
          case Character.DASH_PUNCTUATION, Character.START_PUNCTUATION, Character.END_PUNCTUATION,
              Character.CONNECTOR_PUNCTUATION, Character.OTHER_PUNCTUATION, Character.INITIAL_QUOTE_PUNCTUATION,
              Character.FINAL_QUOTE_PUNCTUATION -> SYMBOL_BASE + codePoint;
          case Character.MATH_SYMBOL, Character.CURRENCY_SYMBOL, Character.MODIFIER_SYMBOL,
              Character.OTHER_SYMBOL -> SYMBOL_BASE + codePoint;
          case Character.SPACE_SEPARATOR, Character.LINE_SEPARATOR, Character.PARAGRAPH_SEPARATOR ->
              SYMBOL_BASE + codePoint;
          case Character.DECIMAL_DIGIT_NUMBER, Character.LETTER_NUMBER, Character.OTHER_NUMBER ->
              LETTER_BASE - 0x100 + (codePoint & 0xff);
          default -> IMPLICIT_BASE + codePoint;
        };
      }
      primary.add(weight);
      secondary.add(0x20);
      tertiary.add(Character.isUpperCase(codePoint) || Character.isTitleCase(codePoint) ? 0x08 : 0x02);
    }
    return new Key(primary, secondary, tertiary);
  }

  /** The characters the root collation treats as a sequence of others. */
  private static String expansionOf(int codePoint) {
    return switch (codePoint) {
      case 0x00df -> "ss";
      case 0x1e9e -> "ss";
      case 0x00e6, 0x00c6 -> "ae";
      case 0x0153, 0x0152 -> "oe";
      case 0xfb00 -> "ff";
      case 0xfb01 -> "fi";
      case 0xfb02 -> "fl";
      default -> null;
    };
  }
}
