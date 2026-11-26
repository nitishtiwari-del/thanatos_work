// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js.regex;

import com.jquense.yup.js.Strings;

/**
 * The canonicalization of the regular expression dialect without the u flag, and the case equivalence classes
 * built from it: a character folds to its uppercase form only when that form is a single code unit, and a
 * character at or above 128 never folds to a character below it.
 */
final class CaseFolding {
  private CaseFolding() {}

  private static final char[] CANONICAL = new char[0x10000];
  private static final char[][] EQUIVALENTS = new char[0x10000][];

  static {
    for (int c = 0; c < 0x10000; c++) {
      CANONICAL[c] = canonicalize((char) c);
    }
    int[] counts = new int[0x10000];
    for (int c = 0; c < 0x10000; c++) {
      counts[CANONICAL[c]]++;
    }
    for (int c = 0; c < 0x10000; c++) {
      EQUIVALENTS[c] = new char[counts[c]];
    }
    int[] fill = new int[0x10000];
    for (int c = 0; c < 0x10000; c++) {
      char canonical = CANONICAL[c];
      EQUIVALENTS[canonical][fill[canonical]++] = (char) c;
    }
  }

  /** The canonical form of one code unit. */
  static char canonicalize(char c) {
    String upper = Strings.toUpperCase(String.valueOf(c));
    if (upper.length() != 1) {
      return c;
    }
    char u = upper.charAt(0);
    if (c >= 128 && u < 128) {
      return c;
    }
    return u;
  }

  /** The canonical form of a character for matching, with the i flag applied. */
  static char fold(char c) {
    return CANONICAL[c];
  }

  /** Adds to a class every character whose canonical form equals that of a character in the range. */
  static void addCaseEquivalents(RegExpNode.ClassAtom target, int lo, int hi) {
    if (hi - lo > 0x10000) {
      target.add(lo, hi);
      return;
    }
    for (int c = lo; c <= hi; c++) {
      for (char equivalent : EQUIVALENTS[CANONICAL[c]]) {
        target.add(equivalent, equivalent);
      }
    }
  }
}
