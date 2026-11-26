// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// The JavaScript regular expression dialect without the u and v flags, in the Annex B grammar V8 accepts:
// identity escapes for unknown sequences, octal escapes, \c controls, empty classes, class ranges that degrade
// when their ends are not single characters, and lookbehind assertions that match in reverse.
package com.jquense.yup.js.regex;

import java.util.ArrayList;
import java.util.List;

/** The parsed pattern, with the flag bits the matcher needs. */
final class RegExpNode {
  final Node root;
  final int groups;
  final java.util.Map<String, Integer> namedGroups;
  final boolean ignoreCase;
  final boolean multiline;
  final boolean dotAll;
  final boolean sticky;
  final boolean global;

  RegExpNode(Node root, int groups, java.util.Map<String, Integer> namedGroups, String flags) {
    this.root = root;
    this.groups = groups;
    this.namedGroups = namedGroups;
    boolean ic = false;
    boolean ml = false;
    boolean da = false;
    boolean st = false;
    boolean gl = false;
    for (int i = 0; i < flags.length(); i++) {
      switch (flags.charAt(i)) {
        case 'i': ic = true; break;
        case 'm': ml = true; break;
        case 's': da = true; break;
        case 'y': st = true; break;
        case 'g': gl = true; break;
        default: break;
      }
    }
    this.ignoreCase = ic;
    this.multiline = ml;
    this.dotAll = da;
    this.sticky = st;
    this.global = gl;
  }

  /** The abstract syntax. */
  interface Node {
    /** The same node matching in the opposite direction, for a lookbehind assertion. */
    Node reverse();
  }

  /** A choice of alternatives, tried in order. */
  static final class Disjunction implements Node {
    final List<Sequence> alternatives = new ArrayList<>();

    public Node reverse() {
      Disjunction out = new Disjunction();
      for (Sequence alternative : alternatives) {
        out.alternatives.add((Sequence) alternative.reverse());
      }
      return out;
    }
  }

  /** A concatenation of terms. */
  static final class Sequence implements Node {
    final List<Term> terms = new ArrayList<>();

    public Node reverse() {
      Sequence out = new Sequence();
      for (int i = terms.size() - 1; i >= 0; i--) {
        out.terms.add((Term) terms.get(i).reverse());
      }
      return out;
    }
  }

  /** One atom with a quantifier: min and max repetitions, greedy or lazy. */
  static final class Term implements Node {
    final Node atom;
    final int min;
    final int max;
    final boolean greedy;
    final boolean reverse;

    final int firstGroup;
    final int lastGroup;

    Term(Node atom, int min, int max, boolean greedy, boolean reverse) {
      this(atom, min, max, greedy, reverse, 0, 0);
    }

    Term(Node atom, int min, int max, boolean greedy, boolean reverse, int firstGroup, int lastGroup) {
      this.atom = atom;
      this.min = min;
      this.max = max;
      this.greedy = greedy;
      this.reverse = reverse;
      this.firstGroup = firstGroup;
      this.lastGroup = lastGroup;
    }

    public Node reverse() {
      return new Term(atom.reverse(), min, max, greedy, true, firstGroup, lastGroup);
    }
  }

  /** A literal character. */
  static final class CharacterAtom implements Node {
    final char value;
    final boolean reverse;

    CharacterAtom(char value, boolean reverse) {
      this.value = value;
      this.reverse = reverse;
    }

    public Node reverse() {
      return new CharacterAtom(value, true);
    }
  }

  /** The dot, matching any character but line terminators unless the s flag is set. */
  static final class DotAtom implements Node {
    final boolean reverse;

    DotAtom(boolean reverse) {
      this.reverse = reverse;
    }

    public Node reverse() {
      return new DotAtom(true);
    }
  }

  /** A character class: positive ranges, nested negated sets and the class's own negation. */
  static final class ClassAtom implements Node {
    final List<int[]> ranges = new ArrayList<>();
    final List<ClassAtom> negatedSets = new ArrayList<>();
    boolean negated;
    final boolean reverse;

    ClassAtom(boolean negated, boolean reverse) {
      this.negated = negated;
      this.reverse = reverse;
    }

    void add(int lo, int hi) {
      ranges.add(new int[] {lo, hi});
    }

    /** Whether the class, without its own negation, contains the character. */
    boolean contains(char c) {
      for (int[] range : ranges) {
        if (c >= range[0] && c <= range[1]) {
          return true;
        }
      }
      for (ClassAtom set : negatedSets) {
        if (!set.containsRaw(c)) {
          return true;
        }
      }
      return false;
    }

    boolean containsRaw(char c) {
      for (int[] range : ranges) {
        if (c >= range[0] && c <= range[1]) {
          return true;
        }
      }
      return false;
    }

    public Node reverse() {
      ClassAtom out = new ClassAtom(negated, true);
      out.ranges.addAll(ranges);
      out.negatedSets.addAll(negatedSets);
      return out;
    }
  }

  /** A group with its body and its number, or zero for a non-capturing group. */
  static final class GroupAtom implements Node {
    final Node body;
    final int number;
    final boolean reverse;

    GroupAtom(Node body, int number, boolean reverse) {
      this.body = body;
      this.number = number;
      this.reverse = reverse;
    }

    public Node reverse() {
      return new GroupAtom(body.reverse(), number, true);
    }
  }

  /** An assertion that looks ahead, positive or negative; its body always matches forward. */
  static final class LookaheadAtom implements Node {
    final Node body;
    final boolean negative;
    final boolean reverse;

    LookaheadAtom(Node body, boolean negative, boolean reverse) {
      this.body = body;
      this.negative = negative;
      this.reverse = reverse;
    }

    public Node reverse() {
      return new LookaheadAtom(body, negative, true);
    }
  }

  /** An assertion that looks behind: its body is a reversed pattern matched leftwards. */
  static final class LookbehindAtom implements Node {
    final Node body;
    final boolean negative;
    final boolean reverse;

    LookbehindAtom(Node body, boolean negative, boolean reverse) {
      this.body = body;
      this.negative = negative;
      this.reverse = reverse;
    }

    public Node reverse() {
      return new LookbehindAtom(body, negative, true);
    }
  }

  /** A backreference by number, matching the empty string when the group has not captured. */
  static final class BackreferenceAtom implements Node {
    final int number;
    final boolean reverse;

    BackreferenceAtom(int number, boolean reverse) {
      this.number = number;
      this.reverse = reverse;
    }

    public Node reverse() {
      return new BackreferenceAtom(number, true);
    }
  }

  /** The atom of a failed control escape outside a class, which never matches and cannot be zeroed. */
  static final class NeverAtom implements Node {
    public Node reverse() {
      return this;
    }
  }

  /** The ^ assertion. */
  static final class StartAtom implements Node {
    final boolean reverse;

    StartAtom(boolean reverse) {
      this.reverse = reverse;
    }

    public Node reverse() {
      return new StartAtom(true);
    }
  }

  /** The $ assertion. */
  static final class EndAtom implements Node {
    final boolean reverse;

    EndAtom(boolean reverse) {
      this.reverse = reverse;
    }

    public Node reverse() {
      return new EndAtom(true);
    }
  }

  /** The word boundary assertion, positive or negative. */
  static final class WordBoundaryAtom implements Node {
    final boolean negated;
    final boolean reverse;

    WordBoundaryAtom(boolean negated, boolean reverse) {
      this.negated = negated;
      this.reverse = reverse;
    }

    public Node reverse() {
      return new WordBoundaryAtom(negated, true);
    }
  }
}
