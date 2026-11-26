/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * Ported from src/util.js of fast-xml-parser.
 */
package fxp.parser;

import fxp.js.JS;
import fxp.js.regexp.MatchResult;
import fxp.js.regexp.RegExpPattern;
import java.util.ArrayList;
import java.util.List;

/**
 * The helpers the parser and the validator share: the XML name production and the property names
 * that are dangerous to use as keys.
 */
public final class ParserUtil {

  /** The name production as the library writes it, matching a whole string. */
  private static final RegExpPattern NAME = RegExpPattern.compile("^[" + nameStartChar() + "]["
      + nameChar() + "]*$", "");

  /** Property names that could lead to prototype pollution or other surprises. */
  public static final List<String> DANGEROUS_PROPERTY_NAMES = List.of(
      "hasOwnProperty", "toString", "valueOf", "__defineGetter__", "__defineSetter__",
      "__lookupGetter__", "__lookupSetter__");

  /** Property names that are never allowed. */
  public static final List<String> CRITICAL_PROPERTIES =
      List.of("__proto__", "constructor", "prototype");

  private ParserUtil() {
  }

  private static String nameStartChar() {
    return ":A-Za-z_\\u00C0-\\u00D6\\u00D8-\\u00F6\\u00F8-\\u02FF\\u0370-\\u037D\\u037F-\\u1FFF"
        + "\\u200C-\\u200D\\u2070-\\u218F\\u2C00-\\u2FEF\\u3001-\\uD7FF\\uF900-\\uFDCF"
        + "\\uFDF0-\\uFFFD";
  }

  private static String nameChar() {
    return nameStartChar() + "\\-.\\d\\u00B7\\u0300-\\u036F\\u203F-\\u2040";
  }

  /**
   * Tells whether a string is a valid XML name, colons included.
   *
   * @param text the string
   * @return true when it is a name
   */
  public static boolean isName(String text) {
    return NAME.firstMatch(text, 0) != null;
  }

  /**
   * Collects every match of a global pattern, as the library's {@code getAllMatches} does.
   *
   * @param text the string to search
   * @param pattern the global pattern
   * @return the matches, in order
   */
  public static List<MatchResult> getAllMatches(String text, RegExpPattern pattern) {
    List<MatchResult> matches = new ArrayList<>();
    int lastIndex = 0;
    while (lastIndex <= text.length()) {
      MatchResult match = pattern.firstMatch(text, lastIndex);
      if (match == null) {
        break;
      }
      matches.add(match);
      lastIndex = match.end() == match.index() ? match.end() + 1 : match.end();
    }
    return matches;
  }

}
