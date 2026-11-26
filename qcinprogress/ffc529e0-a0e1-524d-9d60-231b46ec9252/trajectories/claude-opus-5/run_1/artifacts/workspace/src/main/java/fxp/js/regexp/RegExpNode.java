/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js.regexp;

import java.util.List;

/**
 * One node of a compiled regular expression.
 *
 * <p>Matching follows the continuation style of the ECMAScript pattern semantics: a node matches
 * at a position and, when it succeeds, calls the continuation with the position it reached. A
 * direction of -1 matches backwards, which is how the body of a lookbehind is matched.</p>
 */
abstract class RegExpNode {

  /** What a node calls when it has matched, so that the rest of the pattern can be tried. */
  interface Continuation {

    /**
     * Continues matching.
     *
     * @param position the position the node reached
     * @return the end of the whole match, or -1 when the rest of the pattern failed
     */
    int run(int position);
  }

  /**
   * Matches this node.
   *
   * @param state the state of the match in progress
   * @param position where to match
   * @param direction 1 forwards, -1 backwards
   * @param next what to call once this node has matched
   * @return the end of the whole match, or -1 on failure
   */
  abstract int match(RegExpState state, int position, int direction, Continuation next);

  /**
   * The test a position must pass for this node to match there, when there is one.
   *
   * <p>A pattern that must start with one code unit of a known set can be looked for by skipping
   * the positions that cannot start a match. The test is always conservative: it rejects only
   * positions where the node cannot match.</p>
   *
   * @return the test, or null when no position can be ruled out
   */
  UnitFilter firstUnit() {
    return null;
  }

  /** A test of the code unit at a position, used to skip positions that cannot start a match. */
  interface UnitFilter {

    /**
     * Tells whether a match may start at a position.
     *
     * @param state the state of the match in progress
     * @param index the position
     * @return true when a match may start there
     */
    boolean test(RegExpState state, int index);
  }

  /** Whether the node consumes exactly one code unit, which lets a quantifier loop instead of recurse. */
  boolean isSingleCodeUnit() {
    return false;
  }

  /**
   * Tells whether the single code unit at a position matches, for the quantifier fast path.
   *
   * @param state the state of the match in progress
   * @param index the index of the code unit
   * @return true when it matches
   */
  boolean matchesCodeUnit(RegExpState state, int index) {
    throw new UnsupportedOperationException();
  }

  /** A run of nodes that must match one after another. */
  static final class Sequence extends RegExpNode {

    private final RegExpNode[] nodes;

    Sequence(List<RegExpNode> nodes) {
      this.nodes = nodes.toArray(new RegExpNode[0]);
    }

    @Override
    int match(RegExpState state, int position, int direction, Continuation next) {
      return matchFrom(state, direction > 0 ? 0 : nodes.length - 1, position, direction, next);
    }

    @Override
    UnitFilter firstUnit() {
      return nodes.length == 0 ? null : nodes[0].firstUnit();
    }

    private int matchFrom(RegExpState state, int index, int position, int direction,
        Continuation next) {
      if (index < 0 || index >= nodes.length) {
        return next.run(position);
      }
      int following = direction > 0 ? index + 1 : index - 1;
      return nodes[index].match(state, position, direction,
          reached -> matchFrom(state, following, reached, direction, next));
    }
  }

  /** Alternatives tried from left to right. */
  static final class Alternation extends RegExpNode {

    private final RegExpNode[] alternatives;

    Alternation(List<RegExpNode> alternatives) {
      this.alternatives = alternatives.toArray(new RegExpNode[0]);
    }

    @Override
    UnitFilter firstUnit() {
      UnitFilter[] filters = new UnitFilter[alternatives.length];
      for (int i = 0; i < alternatives.length; i++) {
        filters[i] = alternatives[i].firstUnit();
        if (filters[i] == null) {
          return null;
        }
      }
      return (state, index) -> {
        for (UnitFilter filter : filters) {
          if (filter.test(state, index)) {
            return true;
          }
        }
        return false;
      };
    }

    @Override
    int match(RegExpState state, int position, int direction, Continuation next) {
      for (RegExpNode alternative : alternatives) {
        int end = alternative.match(state, position, direction, next);
        if (end >= 0) {
          return end;
        }
      }
      return -1;
    }
  }

  /** A node that matches nothing and consumes nothing. */
  static final class Empty extends RegExpNode {

    @Override
    int match(RegExpState state, int position, int direction, Continuation next) {
      return next.run(position);
    }
  }

  /** One literal code unit. */
  static final class Literal extends RegExpNode {

    private final char expected;

    Literal(char expected) {
      this.expected = expected;
    }

    @Override
    int match(RegExpState state, int position, int direction, Continuation next) {
      int index = direction > 0 ? position : position - 1;
      if (index < 0 || index >= state.input.length() || !matchesCodeUnit(state, index)) {
        return -1;
      }
      return next.run(position + direction);
    }

    @Override
    boolean isSingleCodeUnit() {
      return true;
    }

    @Override
    UnitFilter firstUnit() {
      return (state, index) -> index < state.input.length() && matchesCodeUnit(state, index);
    }

    @Override
    boolean matchesCodeUnit(RegExpState state, int index) {
      char actual = state.input.charAt(index);
      if (actual == expected) {
        return true;
      }
      return state.ignoreCase && CharClass.canonicalize(actual) == CharClass.canonicalize(expected);
    }
  }

  /** A character class, including {@code .} and the class escapes. */
  static final class Class extends RegExpNode {

    private final CharClass characters;

    Class(CharClass characters) {
      this.characters = characters;
    }

    @Override
    int match(RegExpState state, int position, int direction, Continuation next) {
      int index = direction > 0 ? position : position - 1;
      if (index < 0 || index >= state.input.length() || !matchesCodeUnit(state, index)) {
        return -1;
      }
      return next.run(position + direction);
    }

    @Override
    boolean isSingleCodeUnit() {
      return true;
    }

    @Override
    UnitFilter firstUnit() {
      return (state, index) -> index < state.input.length() && matchesCodeUnit(state, index);
    }

    @Override
    boolean matchesCodeUnit(RegExpState state, int index) {
      return characters.matches(state.input.charAt(index), state.ignoreCase);
    }
  }

  /** The {@code ^} and {@code $} assertions. */
  static final class Anchor extends RegExpNode {

    private final boolean atStart;

    Anchor(boolean atStart) {
      this.atStart = atStart;
    }

    @Override
    int match(RegExpState state, int position, int direction, Continuation next) {
      boolean matched;
      if (atStart) {
        matched = position == 0
            || (state.multiline && isLineTerminator(state.input.charAt(position - 1)));
      } else {
        matched = position == state.input.length()
            || (state.multiline && isLineTerminator(state.input.charAt(position)));
      }
      return matched ? next.run(position) : -1;
    }

    private static boolean isLineTerminator(char c) {
      return c == '\n' || c == '\r' || c == 0x2028 || c == 0x2029;
    }
  }

  /** The {@code \b} and {@code \B} assertions. */
  static final class Boundary extends RegExpNode {

    private final boolean negated;

    Boundary(boolean negated) {
      this.negated = negated;
    }

    @Override
    int match(RegExpState state, int position, int direction, Continuation next) {
      boolean before = isWordCodeUnit(state, position - 1);
      boolean after = isWordCodeUnit(state, position);
      boolean atBoundary = before != after;
      return atBoundary != negated ? next.run(position) : -1;
    }

    private boolean isWordCodeUnit(RegExpState state, int index) {
      if (index < 0 || index >= state.input.length()) {
        return false;
      }
      char c = state.input.charAt(index);
      return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
          || c == '_';
    }
  }

  /** A capturing group. */
  static final class Capture extends RegExpNode {

    private final int index;
    private final RegExpNode body;

    Capture(int index, RegExpNode body) {
      this.index = index;
      this.body = body;
    }

    @Override
    UnitFilter firstUnit() {
      return body.firstUnit();
    }

    @Override
    int match(RegExpState state, int position, int direction, Continuation next) {
      int savedStart = state.captures[2 * index];
      int savedEnd = state.captures[2 * index + 1];
      int end = body.match(state, position, direction, reached -> {
        state.captures[2 * index] = Math.min(position, reached);
        state.captures[2 * index + 1] = Math.max(position, reached);
        int result = next.run(reached);
        if (result < 0) {
          state.captures[2 * index] = savedStart;
          state.captures[2 * index + 1] = savedEnd;
        }
        return result;
      });
      if (end < 0) {
        state.captures[2 * index] = savedStart;
        state.captures[2 * index + 1] = savedEnd;
      }
      return end;
    }
  }

  /** A lookahead or lookbehind, positive or negative. */
  static final class Lookaround extends RegExpNode {

    private final RegExpNode body;
    private final boolean negative;
    private final boolean behind;

    Lookaround(RegExpNode body, boolean negative, boolean behind) {
      this.body = body;
      this.negative = negative;
      this.behind = behind;
    }

    @Override
    UnitFilter firstUnit() {
      return negative || behind ? null : body.firstUnit();
    }

    @Override
    int match(RegExpState state, int position, int direction, Continuation next) {
      int[] saved = state.captures.clone();
      int inner = body.match(state, position, behind ? -1 : 1, reached -> reached);
      if (negative) {
        System.arraycopy(saved, 0, state.captures, 0, saved.length);
        if (inner >= 0) {
          return -1;
        }
        return next.run(position);
      }
      if (inner < 0) {
        System.arraycopy(saved, 0, state.captures, 0, saved.length);
        return -1;
      }
      int end = next.run(position);
      if (end < 0) {
        System.arraycopy(saved, 0, state.captures, 0, saved.length);
      }
      return end;
    }
  }

  /** A backreference to a capturing group. */
  static final class BackReference extends RegExpNode {

    private final int index;

    BackReference(int index) {
      this.index = index;
    }

    @Override
    int match(RegExpState state, int position, int direction, Continuation next) {
      int start = state.captures[2 * index];
      int end = state.captures[2 * index + 1];
      if (start < 0 || end < 0) {
        return next.run(position);
      }
      int length = end - start;
      int from = direction > 0 ? position : position - length;
      if (from < 0 || from + length > state.input.length()) {
        return -1;
      }
      for (int i = 0; i < length; i++) {
        char expected = state.input.charAt(start + i);
        char actual = state.input.charAt(from + i);
        if (actual != expected && (!state.ignoreCase
            || CharClass.canonicalize(actual) != CharClass.canonicalize(expected))) {
          return -1;
        }
      }
      return next.run(position + direction * length);
    }
  }

  /** A quantified node. */
  static final class Repeat extends RegExpNode {

    private final RegExpNode body;
    private final int min;
    private final int max;
    private final boolean greedy;
    private final int captureFrom;
    private final int captureTo;

    Repeat(RegExpNode body, int min, int max, boolean greedy, int captureFrom, int captureTo) {
      this.body = body;
      this.min = min;
      this.max = max;
      this.greedy = greedy;
      this.captureFrom = captureFrom;
      this.captureTo = captureTo;
    }

    @Override
    UnitFilter firstUnit() {
      return min >= 1 && max >= 1 ? body.firstUnit() : null;
    }

    @Override
    int match(RegExpState state, int position, int direction, Continuation next) {
      if (max == 0) {
        return next.run(position);
      }
      if (body.isSingleCodeUnit()) {
        return matchCodeUnits(state, position, direction, next);
      }
      return matchBody(state, min, max, position, direction, next);
    }

    private int matchCodeUnits(RegExpState state, int position, int direction, Continuation next) {
      int available = 0;
      int at = position;
      while (available < max) {
        int index = direction > 0 ? at : at - 1;
        if (index < 0 || index >= state.input.length() || !body.matchesCodeUnit(state, index)) {
          break;
        }
        at += direction;
        available++;
      }
      if (available < min) {
        return -1;
      }
      if (greedy) {
        for (int count = available; count >= min; count--) {
          int end = next.run(position + direction * count);
          if (end >= 0) {
            return end;
          }
        }
      } else {
        for (int count = min; count <= available; count++) {
          int end = next.run(position + direction * count);
          if (end >= 0) {
            return end;
          }
        }
      }
      return -1;
    }

    private int matchBody(RegExpState state, int remainingMin, int remainingMax, int position,
        int direction, Continuation next) {
      if (remainingMax == 0) {
        return next.run(position);
      }
      Continuation repeat = reached -> {
        if (remainingMin == 0 && reached == position) {
          return -1;
        }
        int nextMin = remainingMin == 0 ? 0 : remainingMin - 1;
        int nextMax = remainingMax == Integer.MAX_VALUE ? remainingMax : remainingMax - 1;
        return matchBody(state, nextMin, nextMax, reached, direction, next);
      };
      if (remainingMin == 0 && !greedy) {
        int end = next.run(position);
        if (end >= 0) {
          return end;
        }
      }
      int[] saved = state.captures.clone();
      clearCaptures(state);
      int attempt = body.match(state, position, direction, repeat);
      if (attempt >= 0) {
        return attempt;
      }
      System.arraycopy(saved, 0, state.captures, 0, saved.length);
      if (remainingMin == 0 && greedy) {
        return next.run(position);
      }
      return -1;
    }

    private void clearCaptures(RegExpState state) {
      for (int i = captureFrom; i < captureTo; i++) {
        state.captures[2 * i] = -1;
        state.captures[2 * i + 1] = -1;
      }
    }
  }
}
