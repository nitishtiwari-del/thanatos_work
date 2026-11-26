// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from tiny-case (https://github.com/wsmdio/tiny-case), the word splitting and case conversion the
// object schema's key transforms use.
package com.jquense.yup.util;

import com.jquense.yup.js.JsRegExp;
import com.jquense.yup.js.Strings;
import java.util.List;

/** The word splitting and case conversions of tiny-case: words, camelCase and snakeCase. */
public final class TinyCase {
  private static final JsRegExp WORDS = JsRegExp.create("[A-Z\\u00c0-\\u00d6\\u00d8-\\u00de]?[a-z\\u00df-\\u00f6"
      + "\\u00f8-\\u00ff]+(?:['\\u2019](?:d|ll|m|re|s|t|ve))?(?=[\\u00ac\\u00b1\\u00d7\\u00f7\\u0000-\\u002f"
      + "\\u003a-\\u0040\\u005b-\\u0060\\u007b-\\u00bf\\u2000-\\u206f \\t\\u000b\\f\\u00a0\\ufeff\\n\\r\\u2028"
      + "\\u2029\\u1680\\u180e\\u2000\\u2001\\u2002\\u2003\\u2004\\u2005\\u2006\\u2007\\u2008\\u2009\\u200a"
      + "\\u202f\\u205f\\u3000]|[A-Z\\u00c0-\\u00d6\\u00d8-\\u00de]|$)|(?:[A-Z\\u00c0-\\u00d6\\u00d8-\\u00de]"
      + "|[^\\ud800-\\udfff\\u00ac\\u00b1\\u00d7\\u00f7\\u0000-\\u002f\\u003a-\\u0040\\u005b-\\u0060\\u007b-\\u00bf"
      + "\\u2000-\\u206f \\t\\u000b\\f\\u00a0\\ufeff\\n\\r\\u2028\\u2029\\u1680\\u180e\\u2000\\u2001\\u2002"
      + "\\u2003\\u2004\\u2005\\u2006\\u2007\\u2008\\u2009\\u200a\\u202f\\u205f\\u3000\\d+\\u2700-\\u27bfa-z"
      + "\\u00df-\\u00f6\\u00f8-\\u00ffA-Z\\u00c0-\\u00d6\\u00d8-\\u00de])+(?:['\\u2019](?:D|LL|M|RE|S|T|VE))?"
      + "(?=[\\u00ac\\u00b1\\u00d7\\u00f7\\u0000-\\u002f\\u003a-\\u0040\\u005b-\\u0060\\u007b-\\u00bf"
      + "\\u2000-\\u206f \\t\\u000b\\f\\u00a0\\ufeff\\n\\r\\u2028\\u2029\\u1680\\u180e\\u2000\\u2001\\u2002"
      + "\\u2003\\u2004\\u2005\\u2006\\u2007\\u2008\\u2009\\u200a\\u202f\\u205f\\u3000]|[A-Z\\u00c0-\\u00d6"
      + "\\u00d8-\\u00de](?:[a-z\\u00df-\\u00f6\\u00f8-\\u00ff]|[^\\ud800-\\udfff\\u00ac\\u00b1\\u00d7\\u00f7"
      + "\\u0000-\\u002f\\u003a-\\u0040\\u005b-\\u0060\\u007b-\\u00bf\\u2000-\\u206f \\t\\u000b\\f\\u00a0"
      + "\\ufeff\\n\\r\\u2028\\u2029\\u1680\\u180e\\u2000\\u2001\\u2002\\u2003\\u2004\\u2005\\u2006\\u2007"
      + "\\u2008\\u2009\\u200a\\u202f\\u205f\\u3000\\d+\\u2700-\\u27bfa-z\\u00df-\\u00f6\\u00f8-\\u00ffA-Z"
      + "\\u00c0-\\u00d6\\u00d8-\\u00de])|$)|[A-Z\\u00c0-\\u00d6\\u00d8-\\u00de]?(?:[a-z\\u00df-\\u00f6"
      + "\\u00f8-\\u00ff]|[^\\ud800-\\udfff\\u00ac\\u00b1\\u00d7\\u00f7\\u0000-\\u002f\\u003a-\\u0040\\u005b"
      + "-\\u0060\\u007b-\\u00bf\\u2000-\\u206f \\t\\u000b\\f\\u00a0\\ufeff\\n\\r\\u2028\\u2029\\u1680\\u180e"
      + "\\u2000\\u2001\\u2002\\u2003\\u2004\\u2005\\u2006\\u2007\\u2008\\u2009\\u200a\\u202f\\u205f\\u3000"
      + "\\d+\\u2700-\\u27bfa-z\\u00df-\\u00f6\\u00f8-\\u00ffA-Z\\u00c0-\\u00d6\\u00d8-\\u00de])+"
      + "(?:['\\u2019](?:d|ll|m|re|s|t|ve))?|[A-Z\\u00c0-\\u00d6\\u00d8-\\u00de]+(?:['\\u2019](?:D|LL|M|RE|S|T|VE))?"
      + "|\\d*(?:1ST|2ND|3RD|(?![123])\\dTH)(?=\\b|[a-z_])|\\d*(?:1st|2nd|3rd|(?![123])\\dth)(?=\\b|[A-Z_])"
      + "|\\d+|(?:[\\u2700-\\u27bf]|(?:\\ud83c[\\udde6-\\uddff]){2}|[\\ud800-\\udbff][\\udc00-\\udfff])"
      + "[\\ufe0e\\ufe0f]?(?:[\\u0300-\\u036f\\ufe20-\\ufe2f\\u20d0-\\u20ff]|\\ud83c[\\udffb-\\udfff])?"
      + "(?:\\u200d(?:[^\\ud800-\\udfff]|(?:\\ud83c[\\udde6-\\uddff]){2}|[\\ud800-\\udbff][\\udc00-\\udfff])"
      + "[\\ufe0e\\ufe0f]?(?:[\\u0300-\\u036f\\ufe20-\\ufe2f\\u20d0-\\u20ff]|\\ud83c[\\udffb-\\udfff])?)*",
      "g");

  private TinyCase() {}

  /** The words of a string, as tiny-case's regular expression finds them, or an empty list. */
  public static List<String> words(String str) {
    return WORDS.matchAll(str);
  }

  private static String upperFirst(String str) {
    return Strings.upperFirst(str);
  }

  /** The camelCase of a string. */
  public static String camelCase(String str) {
    StringBuilder acc = new StringBuilder();
    for (String next : words(str)) {
      if (acc.length() == 0) {
        acc.append(Strings.toLowerCase(next));
      } else {
        acc.append(Strings.toUpperCase(next.substring(0, 1)) + Strings.toLowerCase(next.substring(1)));
      }
    }
    return acc.toString();
  }

  private static String join(String str, String separator) {
    StringBuilder joined = new StringBuilder();
    boolean first = true;
    for (String word : words(str)) {
      if (!first) {
        joined.append(separator);
      }
      first = false;
      joined.append(word);
    }
    return Strings.toLowerCase(joined.toString());
  }

  /** The snake_case of a string. */
  public static String snakeCase(String str) {
    return join(str, "_");
  }
}
