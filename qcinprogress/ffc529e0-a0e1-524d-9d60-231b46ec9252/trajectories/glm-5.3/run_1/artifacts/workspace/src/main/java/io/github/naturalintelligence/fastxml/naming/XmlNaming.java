// SPDX-License-Identifier: MIT
// Copyright (c) Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
// Ported from xml-naming (github.com/NaturalIntelligence/xml-naming), MIT licensed.

package io.github.naturalintelligence.fastxml.naming;

/**
 * Validates the Name productions of the XML 1.0 and 1.1 specifications: Name, NCName,
 * QName, NMToken and NMTokens.
 *
 * <p>The port matches the character classes of the productions directly, in code units
 * for XML 1.0 and in code points for XML 1.1, whose supplementary plane range makes a
 * string with a lone surrogate an invalid name, exactly as the unicode mode of the
 * runtime's regular expressions does.</p>
 */
public final class XmlNaming {

  private XmlNaming() {
  }

  /** Returns true when the string is a valid XML Name of the given version. */
  public static boolean name(String text, boolean xml11) {
    if (!xml11) {
      return matchesName10(text, true);
    }
    return matchesName11(text, true);
  }

  /** Returns true when the string is a valid NCName of the given version. */
  public static boolean ncName(String text, boolean xml11) {
    if (!xml11) {
      return matchesName10(text, false);
    }
    return matchesName11(text, false);
  }

  /** Returns true when the string is a valid QName of the given version. */
  public static boolean qName(String text, boolean xml11) {
    if (!xml11) {
      return matchesQName10(text);
    }
    return matchesQName11(text);
  }

  /** Returns true when the string is a valid NMToken of the given version. */
  public static boolean nmToken(String text, boolean xml11) {
    if (text == null || text.isEmpty()) {
      return false;
    }
    if (!xml11) {
      for (int i = 0; i < text.length(); i++) {
        if (!isNameChar10(text.charAt(i))) {
          return false;
        }
      }
      return true;
    }
    if (hasLoneSurrogate(text)) {
      return false;
    }
    int index = 0;
    while (index < text.length()) {
      int codePoint = text.codePointAt(index);
      if (!isNameChar11(codePoint)) {
        return false;
      }
      index += Character.charCount(codePoint);
    }
    return true;
  }

  /** Returns true when the string is a valid NMTokens value of the given version. */
  public static boolean nmTokens(String text, boolean xml11) {
    if (text == null || text.isEmpty()) {
      return false;
    }
    if (isXmlSpace(text.charAt(0)) || isXmlSpace(text.charAt(text.length() - 1))) {
      return false;
    }
    int length = text.length();
    int index = 0;
    while (index < length) {
      if (isXmlSpace(text.charAt(index))) {
        int start = index;
        while (index < length && isXmlSpace(text.charAt(index))) {
          index++;
        }
        if (index == length || index == start) {
          return false;
        }
        continue;
      }
      int start = index;
      while (index < length && !isXmlSpace(text.charAt(index))) {
        index++;
      }
      if (!nmToken(text.substring(start, index), xml11)) {
        return false;
      }
    }
    return true;
  }

  // ------------------------------------------------------------------
  // XML 1.0
  // ------------------------------------------------------------------

  /** Matches ^[nameStart][name]*$ of XML 1.0, optionally allowing colons. */
  private static boolean matchesName10(String text, boolean allowColon) {
    if (text == null || text.isEmpty()) {
      return false;
    }
    for (int i = 0; i < text.length(); i++) {
      char unit = text.charAt(i);
      if (i == 0) {
        if (!isNameStartChar10(unit) || (!allowColon && unit == ':')) {
          return false;
        }
      } else if (!isNameChar10(unit) || (!allowColon && unit == ':')) {
        return false;
      }
    }
    return true;
  }

  /** Matches ^ncName(:ncName)?$ of XML 1.0. */
  private static boolean matchesQName10(String text) {
    if (text == null || text.isEmpty()) {
      return false;
    }
    int colon = text.indexOf(':');
    if (colon < 0) {
      return matchesName10(text, false);
    }
    if (text.indexOf(':', colon + 1) >= 0) {
      return false;
    }
    return matchesName10(text.substring(0, colon), false)
        && matchesName10(text.substring(colon + 1), false);
  }

  /** Returns true when the code unit may start an XML 1.0 name. */
  private static boolean isNameStartChar10(char unit) {
    if (unit == ':' || unit == '_' || (unit >= 'A' && unit <= 'Z')
        || (unit >= 'a' && unit <= 'z')) {
      return true;
    }
    return inRange(unit, 0x00C0, 0x00D6) || inRange(unit, 0x00D8, 0x00F6)
        || inRange(unit, 0x00F8, 0x02FF) || inRange(unit, 0x0370, 0x037D)
        || inRange(unit, 0x037F, 0x0486) || inRange(unit, 0x0488, 0x1FFF)
        || inRange(unit, 0x200C, 0x200D) || inRange(unit, 0x2070, 0x218F)
        || inRange(unit, 0x2C00, 0x2FEF) || inRange(unit, 0x3001, 0xD7FF)
        || inRange(unit, 0xF900, 0xFDCF) || inRange(unit, 0xFDF0, 0xFFFD);
  }

  /** Returns true when the code unit may appear in an XML 1.0 name. */
  private static boolean isNameChar10(char unit) {
    if (isNameStartChar10(unit)) {
      return true;
    }
    return unit == '-' || unit == '.' || (unit >= '0' && unit <= '9') || unit == 0x00B7
        || inRange(unit, 0x0300, 0x036F) || inRange(unit, 0x203F, 0x2040);
  }

  // ------------------------------------------------------------------
  // XML 1.1
  // ------------------------------------------------------------------

  /** Matches ^[nameStart][name]*$ of XML 1.1, optionally allowing colons. */
  private static boolean matchesName11(String text, boolean allowColon) {
    if (text == null || text.isEmpty() || hasLoneSurrogate(text)) {
      return false;
    }
    int index = 0;
    boolean first = true;
    while (index < text.length()) {
      int codePoint = text.codePointAt(index);
      index += Character.charCount(codePoint);
      if (first) {
        if (!isNameStartChar11(codePoint) || (!allowColon && codePoint == ':')) {
          return false;
        }
        first = false;
        continue;
      }
      if (!isNameChar11(codePoint) || (!allowColon && codePoint == ':')) {
        return false;
      }
    }
    return !first;
  }

  /** Matches ^ncName(:ncName)?$ of XML 1.1. */
  private static boolean matchesQName11(String text) {
    if (text == null || text.isEmpty()) {
      return false;
    }
    int colon = text.indexOf(':');
    if (colon < 0) {
      return matchesName11(text, false);
    }
    if (text.indexOf(':', colon + 1) >= 0) {
      return false;
    }
    return matchesName11(text.substring(0, colon), false)
        && matchesName11(text.substring(colon + 1), false);
  }

  /** Returns true when the code point may start an XML 1.1 name. */
  private static boolean isNameStartChar11(int codePoint) {
    if (codePoint == ':' || codePoint == '_' || (codePoint >= 'A' && codePoint <= 'Z')
        || (codePoint >= 'a' && codePoint <= 'z')) {
      return true;
    }
    return inRange(codePoint, 0x00C0, 0x02FF) || inRange(codePoint, 0x0370, 0x037D)
        || inRange(codePoint, 0x037F, 0x0486) || inRange(codePoint, 0x0488, 0x1FFF)
        || inRange(codePoint, 0x200C, 0x200D) || inRange(codePoint, 0x2070, 0x218F)
        || inRange(codePoint, 0x2C00, 0x2FEF) || inRange(codePoint, 0x3001, 0xD7FF)
        || inRange(codePoint, 0xF900, 0xFDCF) || inRange(codePoint, 0xFDF0, 0xFFFD)
        || inRange(codePoint, 0x10000, 0xEFFFF);
  }

  /** Returns true when the code point may appear in an XML 1.1 name. */
  private static boolean isNameChar11(int codePoint) {
    if (isNameStartChar11(codePoint)) {
      return true;
    }
    return codePoint == '-' || codePoint == '.' || (codePoint >= '0' && codePoint <= '9')
        || codePoint == 0x00B7 || inRange(codePoint, 0x0300, 0x036F) || codePoint == 0x0487
        || inRange(codePoint, 0x203F, 0x2040);
  }

  // ------------------------------------------------------------------
  // Shared
  // ------------------------------------------------------------------

  /** Returns true when the value lies in the inclusive range. */
  private static boolean inRange(int value, int low, int high) {
    return value >= low && value <= high;
  }

  /** Returns true when the string contains a surrogate that is not part of a pair. */
  private static boolean hasLoneSurrogate(String text) {
    for (int i = 0; i < text.length(); i++) {
      char unit = text.charAt(i);
      if (Character.isHighSurrogate(unit)) {
        if (i + 1 >= text.length() || !Character.isLowSurrogate(text.charAt(i + 1))) {
          return true;
        }
        i++;
      } else if (Character.isLowSurrogate(unit)) {
        return true;
      }
    }
    return false;
  }

  /** Returns true when the character is one the \s class of the runtime matches. */
  private static boolean isXmlSpace(char unit) {
    return io.github.naturalintelligence.fastxml.js.JsStrings.isWhiteSpace(unit);
  }
}
