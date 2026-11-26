package org.formulajs.js;

import java.util.regex.Pattern;

/**
 * The translation of a JavaScript regular expression source into a Java one, for the patterns the library builds at
 * run time. JavaScript is more forgiving than Java: a brace that does not start a quantifier and an escape before a
 * letter with no special meaning both stand for themselves.
 */
public final class JSRegex {
  private JSRegex() {}

  /** The Java pattern that matches what the JavaScript pattern matches. */
  public static Pattern compile(String source) {
    return Pattern.compile(translate(source));
  }

  private static String translate(String source) {
    StringBuilder out = new StringBuilder();
    int i = 0;
    boolean inClass = false;
    while (i < source.length()) {
      char c = source.charAt(i);
      switch (c) {
        case '\\' -> {
          if (i + 1 >= source.length()) {
            out.append("\\\\");
            i++;
            continue;
          }
          char next = source.charAt(i + 1);
          if (isLetterOrDigit(next) && !isKnownEscape(next)) {
            out.append(Pattern.quote(String.valueOf(next)));
          } else {
            out.append('\\').append(next);
          }
          i += 2;
          continue;
        }
        case '[' -> {
          inClass = true;
          out.append(c);
        }
        case ']' -> {
          inClass = false;
          out.append(c);
        }
        case '{' -> {
          if (inClass || isQuantifier(source, i)) {
            out.append(c);
          } else {
            out.append("\\{");
          }
        }
        case '}' -> {
          if (inClass) {
            out.append(c);
          } else {
            out.append("\\}");
          }
        }
        case '.' -> {
          if (inClass) {
            out.append(c);
          } else {
            out.append("[^\\n\\r\\u2028\\u2029]");
          }
        }
        default -> out.append(c);
      }
      i++;
    }
    return out.toString();
  }

  /** True when a brace at {@code start} opens a complete quantifier. */
  private static boolean isQuantifier(String source, int start) {
    int i = start + 1;
    int digits = 0;
    while (i < source.length() && isDigit(source.charAt(i))) {
      i++;
      digits++;
    }
    if (digits == 0) {
      return false;
    }
    if (i < source.length() && source.charAt(i) == ',') {
      i++;
      while (i < source.length() && isDigit(source.charAt(i))) {
        i++;
      }
    }
    return i < source.length() && source.charAt(i) == '}';
  }

  private static boolean isDigit(char c) {
    return c >= '0' && c <= '9';
  }

  private static boolean isLetterOrDigit(char c) {
    return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || isDigit(c);
  }

  /** The escapes that mean the same in both languages. */
  private static boolean isKnownEscape(char c) {
    return "dDsSwWbBnrtfvAZzGQEkpPxu0123456789".indexOf(c) >= 0;
  }
}
