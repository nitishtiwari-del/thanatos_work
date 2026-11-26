/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js.regexp;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Locale;
import java.util.Map;

/**
 * A set of UTF-16 code units, the character class of a regular expression.
 *
 * <p>Under the {@code i} flag a code unit matches when any member of the set has the same
 * canonical form, so the class keeps the reverse of the canonicalization to try the few code
 * units that could stand for the one being matched.</p>
 */
final class CharClass {

  /** Code units that share a canonical form, keyed by that form. */
  private static final Map<Character, char[]> PREIMAGES = buildPreimages();

  private final List<int[]> ranges = new ArrayList<>();
  private boolean negated;

  /**
   * Canonicalizes a code unit, as the {@code Canonicalize} abstract operation does without the
   * {@code u} flag.
   *
   * @param c the code unit
   * @return its canonical form
   */
  static char canonicalize(char c) {
    char upper = Character.toUpperCase(c);
    if (upper == c) {
      return c;
    }
    if (c >= 128 && upper < 128) {
      return c;
    }
    if (String.valueOf(c).toUpperCase(Locale.ROOT).length() != 1) {
      return c;
    }
    return upper;
  }

  private static Map<Character, char[]> buildPreimages() {
    Map<Character, List<Character>> collected = new HashMap<>();
    for (int c = 0; c <= 0xffff; c++) {
      char canonical = canonicalize((char) c);
      if (canonical != (char) c) {
        collected.computeIfAbsent(canonical, key -> new ArrayList<>()).add((char) c);
      }
    }
    Map<Character, char[]> preimages = new HashMap<>(collected.size() * 2);
    collected.forEach((canonical, members) -> {
      char[] array = new char[members.size()];
      for (int i = 0; i < array.length; i++) {
        array[i] = members.get(i);
      }
      preimages.put(canonical, array);
    });
    return Map.copyOf(preimages);
  }

  /** Marks the class as negated, as a leading {@code ^} does. */
  void negate() {
    negated = true;
  }

  /**
   * Adds one code unit.
   *
   * @param c the code unit
   */
  void add(char c) {
    ranges.add(new int[] {c, c});
  }

  /**
   * Adds a range of code units.
   *
   * @param low the first code unit
   * @param high the last code unit
   */
  void addRange(int low, int high) {
    ranges.add(new int[] {low, high});
  }

  /**
   * Adds every code unit of another class, honouring its negation.
   *
   * @param other the class to add
   */
  void addClass(CharClass other) {
    if (!other.negated) {
      ranges.addAll(other.ranges);
      return;
    }
    List<int[]> sorted = other.sortedRanges();
    int next = 0;
    for (int[] range : sorted) {
      if (range[0] > next) {
        addRange(next, range[0] - 1);
      }
      next = Math.max(next, range[1] + 1);
    }
    if (next <= 0xffff) {
      addRange(next, 0xffff);
    }
  }

  private List<int[]> sortedRanges() {
    List<int[]> sorted = new ArrayList<>(ranges);
    sorted.sort((a, b) -> Integer.compare(a[0], b[0]));
    return sorted;
  }

  /**
   * Tells whether a code unit is a member of the class.
   *
   * @param c the code unit
   * @param ignoreCase whether the {@code i} flag is set
   * @return true when the class matches it
   */
  boolean matches(char c, boolean ignoreCase) {
    boolean found = contains(c);
    if (!found && ignoreCase) {
      char canonical = canonicalize(c);
      if (canonical != c && contains(canonical)) {
        found = true;
      }
      if (!found) {
        char[] preimages = PREIMAGES.get(canonical);
        if (preimages != null) {
          for (char preimage : preimages) {
            if (contains(preimage)) {
              found = true;
              break;
            }
          }
        }
      }
    }
    return found != negated;
  }

  private boolean contains(char c) {
    for (int[] range : ranges) {
      if (c >= range[0] && c <= range[1]) {
        return true;
      }
    }
    return false;
  }

  /**
   * The class of the digits, {@code \d}.
   *
   * @return a new class
   */
  static CharClass digits() {
    CharClass cls = new CharClass();
    cls.addRange('0', '9');
    return cls;
  }

  /**
   * The class of the word characters, {@code \w}.
   *
   * @return a new class
   */
  static CharClass word() {
    CharClass cls = new CharClass();
    cls.addRange('a', 'z');
    cls.addRange('A', 'Z');
    cls.addRange('0', '9');
    cls.add('_');
    return cls;
  }

  /**
   * The class of the whitespace characters, {@code \s}.
   *
   * @return a new class
   */
  static CharClass space() {
    CharClass cls = new CharClass();
    cls.addRange(0x09, 0x0d);
    cls.add(' ');
    cls.add((char) 0x00a0);
    cls.add((char) 0x1680);
    cls.addRange(0x2000, 0x200a);
    cls.add((char) 0x2028);
    cls.add((char) 0x2029);
    cls.add((char) 0x202f);
    cls.add((char) 0x205f);
    cls.add((char) 0x3000);
    cls.add((char) 0xfeff);
    return cls;
  }

  /**
   * The complement of a class.
   *
   * @param cls the class to complement
   * @return a new negated class holding the same ranges
   */
  static CharClass complementOf(CharClass cls) {
    CharClass result = new CharClass();
    result.ranges.addAll(cls.ranges);
    result.negated = !cls.negated;
    return result;
  }

  /**
   * The class matching every code unit, {@code [\s\S]}.
   *
   * @return a new class
   */
  static CharClass any() {
    CharClass cls = new CharClass();
    cls.addRange(0, 0xffff);
    return cls;
  }

  /**
   * The class the {@code .} atom matches without the {@code s} flag.
   *
   * @return a new class excluding the line terminators
   */
  static CharClass dot() {
    CharClass cls = new CharClass();
    cls.add('\n');
    cls.add('\r');
    cls.add((char) 0x2028);
    cls.add((char) 0x2029);
    cls.negate();
    return cls;
  }
}
