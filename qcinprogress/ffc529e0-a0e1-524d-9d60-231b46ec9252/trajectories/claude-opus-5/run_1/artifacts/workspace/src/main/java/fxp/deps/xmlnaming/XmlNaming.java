/*
 * SPDX-License-Identifier: MIT
 *
 * Ported from the xml-naming package (https://www.npmjs.com/package/xml-naming), a runtime
 * dependency of fast-xml-parser.
 */
package fxp.deps.xmlnaming;

/**
 * Validates the XML Name productions, as the xml-naming package does.
 *
 * <p>Only the QName production is reached from the library: the DOCTYPE reader validates entity,
 * notation and element names with it, and the builder validates tag and attribute names with it
 * when {@code sanitizeName} is set.</p>
 *
 * <p>The XML 1.0 character classes are matched code unit by code unit, as the package's regular
 * expressions are compiled without the {@code u} flag; the XML 1.1 classes reach into the
 * supplementary planes, so they are matched code point by code point.</p>
 */
public final class XmlNaming {

  private XmlNaming() {
  }

  /**
   * Tells whether a string is a valid QName, which allows one colon as a prefix separator.
   *
   * @param text the string
   * @param version11 whether to use the XML 1.1 character classes
   * @return true when the string is a QName
   */
  public static boolean qName(String text, boolean version11) {
    int colon = -1;
    for (int i = 0; i < text.length(); i++) {
      if (text.charAt(i) == ':') {
        if (colon >= 0) {
          return false;
        }
        colon = i;
      }
    }
    if (colon < 0) {
      return isNcName(text, 0, text.length(), version11);
    }
    return isNcName(text, 0, colon, version11)
        && isNcName(text, colon + 1, text.length(), version11);
  }

  private static boolean isNcName(String text, int from, int to, boolean version11) {
    if (from >= to) {
      return false;
    }
    int index = from;
    while (index < to) {
      int codePoint = version11 ? text.codePointAt(index) : text.charAt(index);
      boolean allowed = index == from
          ? isNameStartChar(codePoint, version11)
          : isNameChar(codePoint, version11);
      if (!allowed) {
        return false;
      }
      index += version11 ? Character.charCount(codePoint) : 1;
    }
    return true;
  }

  /**
   * Tells whether a code point may start a name, the colon excluded.
   *
   * @param c the code point
   * @param version11 whether to use the XML 1.1 character classes
   * @return true when a name may start with it
   */
  private static boolean isNameStartChar(int c, boolean version11) {
    if ((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '_') {
      return true;
    }
    if (version11) {
      if (c >= 0x00c0 && c <= 0x02ff) {
        return true;
      }
      if (c >= 0x10000 && c <= 0xeffff) {
        return true;
      }
    } else if ((c >= 0x00c0 && c <= 0x00d6) || (c >= 0x00d8 && c <= 0x00f6)
        || (c >= 0x00f8 && c <= 0x02ff)) {
      return true;
    }
    return (c >= 0x0370 && c <= 0x037d) || (c >= 0x037f && c <= 0x0486)
        || (c >= 0x0488 && c <= 0x1fff) || (c >= 0x200c && c <= 0x200d)
        || (c >= 0x2070 && c <= 0x218f) || (c >= 0x2c00 && c <= 0x2fef)
        || (c >= 0x3001 && c <= 0xd7ff) || (c >= 0xf900 && c <= 0xfdcf)
        || (c >= 0xfdf0 && c <= 0xfffd);
  }

  /**
   * Tells whether a code point may appear in a name after its first character.
   *
   * @param c the code point
   * @param version11 whether to use the XML 1.1 character classes
   * @return true when a name may hold it
   */
  private static boolean isNameChar(int c, boolean version11) {
    if (isNameStartChar(c, version11)) {
      return true;
    }
    if (c == '-' || c == '.' || (c >= '0' && c <= '9') || c == 0x00b7) {
      return true;
    }
    if (version11 && c == 0x0487) {
      return true;
    }
    return (c >= 0x0300 && c <= 0x036f) || (c >= 0x203f && c <= 0x2040);
  }
}
