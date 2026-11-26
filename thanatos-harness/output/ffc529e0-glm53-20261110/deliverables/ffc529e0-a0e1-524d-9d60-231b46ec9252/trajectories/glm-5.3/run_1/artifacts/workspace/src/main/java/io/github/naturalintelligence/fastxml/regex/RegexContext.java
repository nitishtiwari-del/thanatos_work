// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.regex;

import io.github.naturalintelligence.fastxml.js.JsStrings;

/** The state of one regular expression match attempt over an input string. */
public final class RegexContext {

  private final String input;
  private final int start;
  private final int[] captureMarks;
  private int[] match;

  public RegexContext(String input, int groupCount, int start) {
    this.input = input;
    this.start = start;
    this.captureMarks = new int[(groupCount + 1) * 2];
    for (int i = 0; i < captureMarks.length; i++) {
      captureMarks[i] = -1;
    }
  }

  /** Stores the match that the successful attempt produced. */
  public void storeMatch(int[] match) {
    this.match = match;
  }

  /** Takes the stored match of the successful attempt, or null when there is none. */
  public int[] takeMatch() {
    return match;
  }

  /** Returns the input's length in code units. */
  int inputLength() {
    return input.length();
  }

  /** Returns the capture marks: two entries, start and end, per capture group. */
  public int[] captures() {
    return captureMarks;
  }

  /** Returns the unit at the position. */
  char charAt(int position) {
    return input.charAt(position);
  }

  /** Returns true when the position holds the line terminator the dot does not match. */
  boolean isLineTerminator(int position) {
    int c = input.charAt(position);
    return c == 0x000A || c == 0x000D || c == 0x2028 || c == 0x2029;
  }

  /** Returns true when the position holds a unit of the \w class. */
  boolean isWordChar(int position) {
    int c = input.charAt(position);
    return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
        || c == '_';
  }

  /** Returns true when the position holds the unit the pattern's ^ assertion needs. */
  boolean isLineFeed(int position) {
    int c = input.charAt(position);
    return c == 0x000A || c == 0x000D || c == 0x2028 || c == 0x2029;
  }

  /** Returns true when the unit at the position matches the given unit, honouring case. */
  boolean matchesUnit(int position, int unit, boolean ignoreCase) {
    return unitsEqual(input.charAt(position), unit, ignoreCase);
  }

  /** Returns true when the two units are equal, canonically when ignoring case. */
  boolean unitsEqual(int first, int second, boolean ignoreCase) {
    if (first == second) {
      return true;
    }
    if (!ignoreCase) {
      return false;
    }
    return canonicalize(first) == canonicalize(second);
  }

  /**
   * Returns ECMAScript's canonicalization of the code unit for case insensitive matching:
   * the uppercase mapping, unless the unit is a special case the specification keeps as is.
   */
  static int canonicalize(int unit) {
    if (unit < 0x80) {
      if (unit >= 'a' && unit <= 'z') {
        return unit - 0x20;
      }
      return unit;
    }
    String upper = JsStrings.toUpperCase(String.valueOf((char) unit));
    if (upper.length() != 1) {
      return unit;
    }
    int mapped = upper.charAt(0);
    if (mapped < unit && unit >= 0x80 && mapped < 0x80) {
      // Characters whose uppercase mapping falls back to ASCII keep their original unit.
      return unit;
    }
    return mapped;
  }

  /** Returns true when the class matches the unit at the position. */
  boolean classContains(RegexNodes.ClassNode node, int position) {
    return classMatchesUnit(node, input.charAt(position));
  }

  /** Returns whether the class matches the given code unit. */
  boolean classMatchesUnit(RegexNodes.ClassNode node, int unit) {
    for (int[] range : node.ranges()) {
      if (unit >= range[0] && unit <= range[1]) {
        return true;
      }
    }
    if (node.ignoreCase()) {
      int canonical = canonicalize(unit);
      if (canonical != unit) {
        for (int[] range : node.ranges()) {
          if (canonical >= range[0] && canonical <= range[1]) {
            return true;
          }
        }
      }
    }
    for (RegexNodes.Node child : node.classes()) {
      if (child instanceof RegexNodes.ClassNode sub) {
        // A nested class escape matches when its own units match, negated ones apart.
        if (classMatchesUnit(sub, unit) != sub.negated()) {
          return true;
        }
      }
    }
    return false;
  }

  /**
   * Matches the child of a look behind assertion at every position up to the given one,
   * returning true when at least one attempt ends exactly at the given position.
   */
  boolean matchBackwards(RegexNodes.Node child, int position) {
    for (int from = position; from >= start; from--) {
      int[] marks = captureMarks.clone();
      boolean matched = child.match(this, from, (c, p) -> p == position);
      if (matched) {
        return true;
      }
      System.arraycopy(marks, 0, captureMarks, 0, marks.length);
    }
    return false;
  }
}
