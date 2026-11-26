/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js.regex;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/** A set of UTF-16 code units, as a character class of a regular expression describes it. */
public final class CharSet {
  private final List<int[]> ranges = new ArrayList<>();
  private boolean negated;

  /** The {@code \s} class: ECMAScript white space and line terminators. */
  public static final CharSet SPACE = ofChars(0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x20, 0xa0, 0x1680,
      0x2028, 0x2029, 0x202f, 0x205f, 0x3000, 0xfeff).addRange(0x2000, 0x200a);
  /** The {@code \d} class. */
  public static final CharSet DIGIT = new CharSet().addRange('0', '9');
  /** The {@code \w} class. */
  public static final CharSet WORD =
      new CharSet().addRange('a', 'z').addRange('A', 'Z').addRange('0', '9').addRange('_', '_');

  private static CharSet ofChars(int... chars) {
    CharSet set = new CharSet();
    for (int c : chars) set.addRange(c, c);
    return set;
  }

  public CharSet addRange(int from, int to) {
    ranges.add(new int[] {from, to});
    return this;
  }

  public CharSet addSet(CharSet other) {
    if (other.negated) {
      int previous = 0;
      List<int[]> sorted = new ArrayList<>(other.ranges);
      sorted.sort((a, b) -> Integer.compare(a[0], b[0]));
      for (int[] range : sorted) {
        if (range[0] > previous) addRange(previous, range[0] - 1);
        previous = Math.max(previous, range[1] + 1);
      }
      if (previous <= 0xffff) addRange(previous, 0xffff);
    } else {
      ranges.addAll(other.ranges);
    }
    return this;
  }

  public CharSet negate() {
    negated = !negated;
    return this;
  }

  public boolean isEmpty() {
    return ranges.isEmpty() && !negated;
  }

  /** Whether the set holds a code unit, with the case folding of the {@code i} flag. */
  public boolean contains(char c, boolean ignoreCase) {
    boolean found = containsRaw(c);
    if (!found && ignoreCase) {
      for (char equivalent : equivalents(c)) {
        if (equivalent != c && containsRaw(equivalent)) {
          found = true;
          break;
        }
      }
    }
    return found != negated;
  }

  private boolean containsRaw(char c) {
    for (int[] range : ranges) {
      if (c >= range[0] && c <= range[1]) return true;
    }
    return false;
  }

  // -------------------------------------------------------------------------------------------
  // Case folding

  private static final char[][] EQUIVALENTS = new char[0x10000][];
  private static boolean foldingBuilt;

  /** {@code Canonicalize}: the case folding of a regular expression without the u flag. */
  public static char canonicalize(char c) {
    char upper = Character.toUpperCase(c);
    if (c >= 128 && upper < 128) return c;
    return upper;
  }

  /** Every code unit that canonicalizes the same way as this one. */
  public static char[] equivalents(char c) {
    buildFolding();
    char[] group = EQUIVALENTS[c];
    return group == null ? new char[] {c} : group;
  }

  private static synchronized void buildFolding() {
    if (foldingBuilt) return;
    Map<Character, List<Character>> groups = new HashMap<>();
    for (int i = 0; i <= 0xffff; i++) {
      char c = (char) i;
      groups.computeIfAbsent(canonicalize(c), key -> new ArrayList<>()).add(c);
    }
    for (List<Character> group : groups.values()) {
      if (group.size() < 2) continue;
      char[] members = new char[group.size()];
      for (int i = 0; i < members.length; i++) members[i] = group.get(i);
      for (char member : members) EQUIVALENTS[member] = members;
    }
    foldingBuilt = true;
  }
}
