/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js.regex;

/**
 * One node of a parsed regular expression. Matching is the backtracking walk the ECMAScript
 * specification describes: every node matches at a position and calls a continuation with the
 * position it reached. {@code direction} is -1 inside a lookbehind, where nodes match leftwards.
 */
public abstract class Node {
  /** What to do once a node has matched. */
  public interface Cont {
    boolean run(int position);
  }

  public abstract boolean match(Matcher m, int position, int direction, Cont next);

  /** Whether the node always consumes exactly one code unit and captures nothing. */
  boolean isSingleChar() {
    return false;
  }

  boolean matchesChar(Matcher m, char c) {
    throw new UnsupportedOperationException();
  }

  /** The empty pattern. */
  public static final class Empty extends Node {
    @Override
    public boolean match(Matcher m, int position, int direction, Cont next) {
      return next.run(position);
    }
  }

  /** A sequence of nodes. */
  public static final class Seq extends Node {
    private final Node[] parts;

    public Seq(Node[] parts) {
      this.parts = parts;
    }

    @Override
    public boolean match(Matcher m, int position, int direction, Cont next) {
      return step(m, position, direction, next, direction > 0 ? 0 : parts.length - 1);
    }

    private boolean step(Matcher m, int position, int direction, Cont next, int index) {
      if (index < 0 || index >= parts.length) return next.run(position);
      return parts[index].match(m, position, direction,
          reached -> step(m, reached, direction, next, index + direction));
    }
  }

  /** Alternatives, tried left to right. */
  public static final class Alt extends Node {
    private final Node[] options;

    public Alt(Node[] options) {
      this.options = options;
    }

    @Override
    public boolean match(Matcher m, int position, int direction, Cont next) {
      for (Node option : options) {
        int[] saved = m.saveCaptures();
        if (option.match(m, position, direction, next)) return true;
        m.restoreCaptures(saved);
      }
      return false;
    }
  }

  /** One literal code unit. */
  public static final class Char extends Node {
    private final char value;

    public Char(char value) {
      this.value = value;
    }

    @Override
    public boolean match(Matcher m, int position, int direction, Cont next) {
      int index = direction > 0 ? position : position - 1;
      if (index < 0 || index >= m.input.length()) return false;
      if (!matchesChar(m, m.input.charAt(index))) return false;
      return next.run(position + direction);
    }

    @Override
    boolean isSingleChar() {
      return true;
    }

    @Override
    boolean matchesChar(Matcher m, char c) {
      if (c == value) return true;
      return m.ignoreCase && CharSet.canonicalize(c) == CharSet.canonicalize(value);
    }
  }

  /** A character class. */
  public static final class Class extends Node {
    private final CharSet set;

    public Class(CharSet set) {
      this.set = set;
    }

    @Override
    public boolean match(Matcher m, int position, int direction, Cont next) {
      int index = direction > 0 ? position : position - 1;
      if (index < 0 || index >= m.input.length()) return false;
      if (!matchesChar(m, m.input.charAt(index))) return false;
      return next.run(position + direction);
    }

    @Override
    boolean isSingleChar() {
      return true;
    }

    @Override
    boolean matchesChar(Matcher m, char c) {
      return set.contains(c, m.ignoreCase);
    }
  }

  /** The {@code .} atom. */
  public static final class AnyChar extends Node {
    @Override
    public boolean match(Matcher m, int position, int direction, Cont next) {
      int index = direction > 0 ? position : position - 1;
      if (index < 0 || index >= m.input.length()) return false;
      if (!matchesChar(m, m.input.charAt(index))) return false;
      return next.run(position + direction);
    }

    @Override
    boolean isSingleChar() {
      return true;
    }

    @Override
    boolean matchesChar(Matcher m, char c) {
      return m.dotAll || !isLineTerminator(c);
    }
  }

  static boolean isLineTerminator(char c) {
    return c == '\n' || c == '\r' || c == 0x2028 || c == 0x2029;
  }

  /** {@code ^}, {@code $}, {@code \b} and {@code \B}. */
  public static final class Assertion extends Node {
    public static final int BEGIN = 0;
    public static final int END = 1;
    public static final int WORD_BOUNDARY = 2;
    public static final int NOT_WORD_BOUNDARY = 3;

    private final int kind;

    public Assertion(int kind) {
      this.kind = kind;
    }

    @Override
    public boolean match(Matcher m, int position, int direction, Cont next) {
      boolean holds;
      switch (kind) {
        case BEGIN:
          holds = position == 0
              || (m.multiline && isLineTerminator(m.input.charAt(position - 1)));
          break;
        case END:
          holds = position == m.input.length()
              || (m.multiline && isLineTerminator(m.input.charAt(position)));
          break;
        default:
          boolean before = position > 0 && isWord(m, m.input.charAt(position - 1));
          boolean after =
              position < m.input.length() && isWord(m, m.input.charAt(position));
          holds = (before != after) == (kind == WORD_BOUNDARY);
      }
      return holds && next.run(position);
    }

    private static boolean isWord(Matcher m, char c) {
      return CharSet.WORD.contains(c, m.ignoreCase);
    }
  }

  /** A capturing group. */
  public static final class Capture extends Node {
    private final int index;
    private final Node body;

    public Capture(int index, Node body) {
      this.index = index;
      this.body = body;
    }

    @Override
    public boolean match(Matcher m, int position, int direction, Cont next) {
      int previousStart = m.captures[2 * index];
      int previousEnd = m.captures[2 * index + 1];
      boolean matched = body.match(m, position, direction, reached -> {
        m.captures[2 * index] = Math.min(position, reached);
        m.captures[2 * index + 1] = Math.max(position, reached);
        if (next.run(reached)) return true;
        m.captures[2 * index] = previousStart;
        m.captures[2 * index + 1] = previousEnd;
        return false;
      });
      if (!matched) {
        m.captures[2 * index] = previousStart;
        m.captures[2 * index + 1] = previousEnd;
      }
      return matched;
    }
  }

  /** A lookahead or lookbehind, positive or negative. */
  public static final class Look extends Node {
    private final Node body;
    private final boolean behind;
    private final boolean negative;

    public Look(Node body, boolean behind, boolean negative) {
      this.body = body;
      this.behind = behind;
      this.negative = negative;
    }

    @Override
    public boolean match(Matcher m, int position, int direction, Cont next) {
      int[] saved = m.saveCaptures();
      boolean matched = body.match(m, position, behind ? -1 : 1, reached -> true);
      if (negative) {
        m.restoreCaptures(saved);
        return !matched && next.run(position);
      }
      if (!matched) {
        m.restoreCaptures(saved);
        return false;
      }
      if (next.run(position)) return true;
      m.restoreCaptures(saved);
      return false;
    }
  }

  /** A back reference. */
  public static final class BackRef extends Node {
    private final int index;

    public BackRef(int index) {
      this.index = index;
    }

    @Override
    public boolean match(Matcher m, int position, int direction, Cont next) {
      int start = m.captures[2 * index];
      int end = m.captures[2 * index + 1];
      if (start < 0 || end < 0) return next.run(position);
      int length = end - start;
      int from = direction > 0 ? position : position - length;
      if (from < 0 || from + length > m.input.length()) return false;
      for (int i = 0; i < length; i++) {
        char expected = m.input.charAt(start + i);
        char actual = m.input.charAt(from + i);
        if (expected != actual
            && (!m.ignoreCase
                || CharSet.canonicalize(expected) != CharSet.canonicalize(actual))) {
          return false;
        }
      }
      return next.run(direction > 0 ? position + length : position - length);
    }
  }

  /** A quantified node. */
  public static final class Repeat extends Node {
    private final Node body;
    private final int min;
    private final int max;
    private final boolean greedy;
    private final int firstCapture;
    private final int lastCapture;

    public Repeat(Node body, int min, int max, boolean greedy, int firstCapture, int lastCapture) {
      this.body = body;
      this.min = min;
      this.max = max;
      this.greedy = greedy;
      this.firstCapture = firstCapture;
      this.lastCapture = lastCapture;
    }

    @Override
    public boolean match(Matcher m, int position, int direction, Cont next) {
      if (body.isSingleChar()) return matchSimple(m, position, direction, next);
      return repeat(m, position, direction, next, 0);
    }

    /** A run of a one-code-unit body: matched without recursion. */
    private boolean matchSimple(Matcher m, int position, int direction, Cont next) {
      if (greedy) {
        int count = 0;
        int at = position;
        while (count < max && consumes(m, at, direction)) {
          at += direction;
          count++;
        }
        if (count < min) return false;
        while (true) {
          if (next.run(at)) return true;
          if (count == min) return false;
          at -= direction;
          count--;
        }
      }
      int count = 0;
      int at = position;
      while (count < min) {
        if (!consumes(m, at, direction)) return false;
        at += direction;
        count++;
      }
      while (true) {
        if (next.run(at)) return true;
        if (count == max || !consumes(m, at, direction)) return false;
        at += direction;
        count++;
      }
    }

    private boolean consumes(Matcher m, int at, int direction) {
      int index = direction > 0 ? at : at - 1;
      return index >= 0 && index < m.input.length()
          && body.matchesChar(m, m.input.charAt(index));
    }

    private boolean repeat(Matcher m, int position, int direction, Cont next, int count) {
      boolean mandatory = count < min;
      if (!mandatory && !greedy && next.run(position)) return true;
      if (count < max) {
        int[] saved = m.saveCaptures();
        m.clearCaptures(firstCapture, lastCapture);
        boolean matched = body.match(m, position, direction, reached -> {
          if (!mandatory && reached == position) return false;
          return repeat(m, reached, direction, next, count + 1);
        });
        if (matched) return true;
        m.restoreCaptures(saved);
      }
      return !mandatory && greedy && next.run(position);
    }
  }
}
