// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.parser;

import io.github.naturalintelligence.fastxml.js.JsArray;
import io.github.naturalintelligence.fastxml.js.JsRegExp;
import io.github.naturalintelligence.fastxml.js.JsValue;

import java.util.ArrayList;
import java.util.List;

/** The shared helpers of the parser: name validation and the matches of a pattern. */
public final class ParserUtil {

  /** The names the parser renames, because they are inherited from Object.prototype. */
  public static final List<String> DANGEROUS_PROPERTY_NAMES = List.of(
      "hasOwnProperty", "toString", "valueOf", "__defineGetter__", "__defineSetter__",
      "__lookupGetter__", "__lookupSetter__");

  /** The names the parser rejects outright. */
  public static final List<String> CRITICAL_PROPERTIES = List.of(
      "__proto__", "constructor", "prototype");

  private static final JsRegExp NAME_REGEXP = JsRegExp.create(
      "^[:A-Za-z_\\u00C0-\\u00D6\\u00D8-\\u00F6\\u00F8-\\u02FF\\u0370-\\u037D"
          + "\\u037F-\\u1FFF\\u200C-\\u200D\\u2070-\\u218F\\u2C00-\\u2FEF"
          + "\\u3001-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFFD]"
          + "[:A-Za-z_\\u00C0-\\u00D6\\u00D8-\\u00F6\\u00F8-\\u02FF\\u0370-\\u037D"
          + "\\u037F-\\u1FFF\\u200C-\\u200D\\u2070-\\u218F\\u2C00-\\u2FEF"
          + "\\u3001-\\uD7FF\\uF900-\\uFDCF\\uFDF0-\\uFFFD\\-.\\d\\u00B7"
          + "\\u0300-\\u036F\\u203F-\\u2040]*$", "");

  private ParserUtil() {
  }

  /** Returns true when the string is a valid name, as the parser's util.isName does. */
  public static boolean isName(String text) {
    return NAME_REGEXP.test(text);
  }

  /**
   * Returns every match of the pattern in the string, each with its start index, as the
   * parser's getAllMatches does for a global pattern.
   */
  public static List<JsArray> getAllMatches(String text, JsRegExp regex) {
    List<JsArray> matches = new ArrayList<>();
    JsArray match = regex.exec(text);
    while (match != null) {
      JsArray allMatches = JsValue.array();
      allMatches.set("startIndex", JsValue.of(
          regex.lastIndex() - match.at(0).asString().length()));
      for (int index = 0; index < match.size(); index++) {
        allMatches.push(match.at(index));
      }
      matches.add(allMatches);
      match = regex.exec(text);
    }
    return matches;
  }
}
