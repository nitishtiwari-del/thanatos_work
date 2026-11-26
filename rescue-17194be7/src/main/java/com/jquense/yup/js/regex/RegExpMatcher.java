// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js.regex;

import java.util.List;

/**
 * The backtracking matcher of a parsed pattern. Every atom consumes characters in the direction its node
 * names: forward, or leftward inside a lookbehind, whose body the parser stored reversed. A branch point
 * saves the capture spans and restores them when its attempt fails, which is what JavaScript's
 * backtracking does to them.
 */
final class RegExpMatcher {
  /** The rest of the match, asked whether it succeeds at a position. */
  private interface Cont {
    boolean go(int pos);
  }

  private final String input;
  private final RegExpNode root;
  private final int[] starts;
  private final int[] ends;
  private final boolean ignoreCase;

  RegExpMatcher(String input, RegExpNode root, int groups) {
    this.input = input;
    this.root = root;
    this.starts = new int[groups + 1];
    this.ends = new int[groups + 1];
    this.ignoreCase = root.ignoreCase;
  }

  /**
   * Matches the pattern starting at a position, or anywhere at or after it; returns the end of the match or
   * -1, with the capture spans left in place for the caller to read.
   */
  int match(int start, boolean sticky) {
    int limit = input.length();
    for (int p = start; ; p++) {
      java.util.Arrays.fill(starts, -1);
      java.util.Arrays.fill(ends, -1);
      final int from = p;
      int[] end = {-1};
      if (matchNode(root.root, p, pos -> {
        end[0] = pos;
        return true;
      })) {
        starts[0] = from;
        ends[0] = end[0];
        return end[0];
      }
      if (sticky || p >= limit) {
        return -1;
      }
    }
  }

  int groupStart(int group) {
    return starts[group];
  }

  int groupEnd(int group) {
    return ends[group];
  }

  private void restore(int[] savedStarts, int[] savedEnds) {
    System.arraycopy(savedStarts, 0, starts, 0, starts.length);
    System.arraycopy(savedEnds, 0, ends, 0, ends.length);
  }

  private boolean matchNode(RegExpNode.Node node, int pos, Cont k) {
    if (node instanceof RegExpNode.Sequence sequence) {
      return matchSequence(sequence, pos, k);
    }
    return matchAtom(node, pos, k);
  }

  private boolean matchSequence(RegExpNode.Sequence sequence, int pos, Cont k) {
    return matchTerms(sequence.terms, 0, pos, k);
  }

  private boolean matchTerms(List<RegExpNode.Term> terms, int index, int pos, Cont k) {
    if (index >= terms.size()) {
      return k.go(pos);
    }
    RegExpNode.Term term = terms.get(index);
    return matchTerm(term, pos, next -> matchTerms(terms, index + 1, next, k));
  }

  /** One quantified atom, repeated with the empty-match rule of the specification. */
  private boolean matchTerm(RegExpNode.Term term, int pos, Cont k) {
    if (term.atom instanceof RegExpNode.NeverAtom) {
      return false;
    }
    return repeat(term, 0, pos, k);
  }

  private boolean repeat(RegExpNode.Term term, int count, int pos, Cont k) {
    boolean canStop = count >= term.min;
    if (!term.greedy && canStop && k.go(pos)) {
      return true;
    }
    if (count < term.max) {
      int[] savedStarts = starts.clone();
      int[] savedEnds = ends.clone();
      for (int g = term.firstGroup; g <= term.lastGroup; g++) {
        starts[g] = -1;
        ends[g] = -1;
      }
      boolean more = matchAtom(term.atom, pos, next -> {
        if (next == pos && count >= term.min) {
          // An empty iteration with nothing left to repeat leaves the captures as they were.
          restore(savedStarts, savedEnds);
          return k.go(pos);
        }
        return repeat(term, count + 1, next, k);
      });
      if (more) {
        return true;
      }
      restore(savedStarts, savedEnds);
    }
    if (canStop && term.greedy) {
      return k.go(pos);
    }
    return false;
  }

  private boolean matchAtom(RegExpNode.Node atom, int pos, Cont k) {
    if (atom instanceof RegExpNode.CharacterAtom c) {
      return matchCharacter(c, pos, k);
    }
    if (atom instanceof RegExpNode.DotAtom dot) {
      int index = dot.reverse ? pos - 1 : pos;
      if (index < 0 || index >= input.length()) {
        return false;
      }
      if (!root.dotAll && isLineTerminator(input.charAt(index))) {
        return false;
      }
      return k.go(dot.reverse ? pos - 1 : pos + 1);
    }
    if (atom instanceof RegExpNode.ClassAtom cls) {
      int index = cls.reverse ? pos - 1 : pos;
      if (index < 0 || index >= input.length()) {
        return false;
      }
      char c = input.charAt(index);
      if (cls.negated == cls.contains(c)) {
        return false;
      }
      return k.go(cls.reverse ? pos - 1 : pos + 1);
    }
    if (atom instanceof RegExpNode.GroupAtom group) {
      return matchGroup(group, pos, k);
    }
    if (atom instanceof RegExpNode.LookaheadAtom lookahead) {
      return matchLookahead(lookahead, pos, k);
    }
    if (atom instanceof RegExpNode.LookbehindAtom lookbehind) {
      return matchLookbehind(lookbehind, pos, k);
    }
    if (atom instanceof RegExpNode.BackreferenceAtom back) {
      return matchBackreference(back, pos, k);
    }
    if (atom instanceof RegExpNode.StartAtom start) {
      if (pos != 0 && !(root.multiline && pos > 0 && isLineTerminator(input.charAt(pos - 1)))) {
        return false;
      }
      return k.go(pos);
    }
    if (atom instanceof RegExpNode.EndAtom) {
      if (pos != input.length() && !(root.multiline && isLineTerminator(input.charAt(pos)))) {
        return false;
      }
      return k.go(pos);
    }
    if (atom instanceof RegExpNode.WordBoundaryAtom boundary) {
      boolean before = pos > 0 && isWord(input.charAt(pos - 1));
      boolean after = pos < input.length() && isWord(input.charAt(pos));
      boolean isBoundary = before != after;
      if (isBoundary == boundary.negated) {
        return false;
      }
      return k.go(pos);
    }
    if (atom instanceof RegExpNode.Disjunction disjunction) {
      for (RegExpNode.Sequence alternative : disjunction.alternatives) {
        int[] savedStarts = starts.clone();
        int[] savedEnds = ends.clone();
        if (matchSequence(alternative, pos, k)) {
          return true;
        }
        restore(savedStarts, savedEnds);
      }
      return false;
    }
    return false;
  }

  private boolean matchCharacter(RegExpNode.CharacterAtom atom, int pos, Cont k) {
    char expected = atom.value;
    int index = atom.reverse ? pos - 1 : pos;
    if (index < 0 || index >= input.length()) {
      return false;
    }
    char actual = input.charAt(index);
    if (ignoreCase ? CaseFolding.fold(actual) != CaseFolding.fold(expected) : actual != expected) {
      return false;
    }
    return k.go(atom.reverse ? pos - 1 : pos + 1);
  }

  private boolean matchGroup(RegExpNode.GroupAtom group, int pos, Cont k) {
    int[] savedStarts = starts.clone();
    int[] savedEnds = ends.clone();
    int number = group.number;
    boolean matched = matchNode(group.body, pos, next -> {
      if (number > 0) {
        if (group.reverse) {
          starts[number] = next;
          ends[number] = pos;
        } else {
          starts[number] = pos;
          ends[number] = next;
        }
      }
      return k.go(next);
    });
    if (!matched) {
      restore(savedStarts, savedEnds);
    }
    return matched;
  }

  private boolean matchLookahead(RegExpNode.LookaheadAtom lookahead, int pos, Cont k) {
    if (lookahead.negative) {
      int[] savedStarts = starts.clone();
      int[] savedEnds = ends.clone();
      boolean matched = matchNode(lookahead.body, pos, next -> true);
      restore(savedStarts, savedEnds);
      if (matched) {
        return false;
      }
      return k.go(pos);
    }
    int[] savedStarts = starts.clone();
    int[] savedEnds = ends.clone();
    boolean matched = matchNode(lookahead.body, pos, next -> true);
    if (!matched) {
      restore(savedStarts, savedEnds);
      return false;
    }
    return k.go(pos);
  }

  private boolean matchLookbehind(RegExpNode.LookbehindAtom lookbehind, int pos, Cont k) {
    if (lookbehind.negative) {
      int[] savedStarts = starts.clone();
      int[] savedEnds = ends.clone();
      boolean matched = matchNode(lookbehind.body, pos, next -> true);
      restore(savedStarts, savedEnds);
      if (matched) {
        return false;
      }
      return k.go(pos);
    }
    int[] savedStarts = starts.clone();
    int[] savedEnds = ends.clone();
    boolean matched = matchNode(lookbehind.body, pos, next -> true);
    if (!matched) {
      restore(savedStarts, savedEnds);
      return false;
    }
    return k.go(pos);
  }

  private boolean matchBackreference(RegExpNode.BackreferenceAtom back, int pos, Cont k) {
    int number = back.number;
    if (number >= starts.length) {
      return false;
    }
    if (starts[number] < 0) {
      return k.go(pos);
    }
    int start = starts[number];
    int end = ends[number];
    int length = end - start;
    if (back.reverse) {
      if (pos - length < 0) {
        return false;
      }
      for (int i = 0; i < length; i++) {
        char expected = input.charAt(end - 1 - i);
        char actual = input.charAt(pos - 1 - i);
        if (ignoreCase ? CaseFolding.fold(actual) != CaseFolding.fold(expected) : actual != expected) {
          return false;
        }
      }
      return k.go(pos - length);
    }
    if (pos + length > input.length()) {
      return false;
    }
    for (int i = 0; i < length; i++) {
      char expected = input.charAt(start + i);
      char actual = input.charAt(pos + i);
      if (ignoreCase ? CaseFolding.fold(actual) != CaseFolding.fold(expected) : actual != expected) {
        return false;
      }
    }
    return k.go(pos + length);
  }

  static boolean isLineTerminator(char c) {
    return c == '\n' || c == '\r' || c == '\u2028' || c == '\u2029';
  }

  static boolean isWord(char c) {
    return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_';
  }
}
