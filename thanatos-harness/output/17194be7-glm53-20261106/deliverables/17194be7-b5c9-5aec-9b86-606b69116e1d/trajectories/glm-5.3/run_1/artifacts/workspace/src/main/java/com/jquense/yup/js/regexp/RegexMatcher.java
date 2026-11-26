// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js.regexp;

import java.util.List;

/**
 * The backtracking matcher for a parsed pattern, over UTF-16 code units, with the runtime's
 * canonicalization for the i flag and its semantics for quantifiers and lookaround.
 */
final class RegexMatcher {
  /** One more step of matching, called with the position to continue from. */
  @FunctionalInterface
  interface Continuation {
    boolean match(int position);
  }

  private final RegexNode root;
  private final boolean ignoreCase;
  private final boolean multiline;
  private final boolean dotAll;
  private final String input;
  private final int length;
  private final int[] groupStart;
  private final int[] groupEnd;
  private final boolean[] groupSet;

  private RegexMatcher(RegexNode root, boolean ignoreCase, boolean multiline, boolean dotAll, String input, int groupCount) {
    this.root = root;
    this.ignoreCase = ignoreCase;
    this.multiline = multiline;
    this.dotAll = dotAll;
    this.input = input;
    this.length = input.length();
    this.groupStart = new int[groupCount + 1];
    this.groupEnd = new int[groupCount + 1];
    this.groupSet = new boolean[groupCount + 1];
  }

  /** The flags a pattern is matched with. */
  public record Flags(boolean ignoreCase, boolean multiline, boolean dotAll) {}

  /**
   * The end of the match that starts at the given position, or -1 when the pattern does not match
   * there. The whole pattern must match, so the continuation accepts any end and returns it.
   */
  public static int matchAt(RegexNode root, String input, int start, Flags flags, int groupCount) {
    RegexMatcher matcher =
        new RegexMatcher(
            root, flags.ignoreCase(), flags.multiline(), flags.dotAll(), input, groupCount);
    int[] end = {-1};
    boolean matched = matcher.match(root, start, position -> {
      end[0] = position;
      return true;
    });
    return matched ? end[0] : -1;
  }

  // -------------------------------------------------------------------------------------------------------------------
  // Nodes

  private boolean match(RegexNode node, int pos, Continuation continuation) {
    if (node instanceof RegexNode.Alternation alt) {
      for (RegexNode branch : alt.branches()) {
        if (match(branch, pos, continuation)) return true;
      }
      return false;
    }
    if (node instanceof RegexNode.Sequence seq) {
      return matchSequence(seq.nodes(), 0, pos, continuation);
    }
    if (node instanceof RegexNode.Repeat repeat) {
      return matchRepeat(repeat, pos, continuation);
    }
    if (node instanceof RegexNode.Capture capture) {
      return matchCapture(capture, pos, continuation);
    }
    if (node instanceof RegexNode.Look look) {
      return matchLook(look, pos, continuation);
    }
    if (node instanceof RegexNode.Literal literal) {
      if (pos >= length) return false;
      if (!charMatches(literal.value(), input.charAt(pos))) return false;
      return continuation.match(pos + 1);
    }
    if (node instanceof RegexNode.AnyChar) {
      if (pos >= length) return false;
      if (!dotAll && isLineTerminator(input.charAt(pos))) return false;
      return continuation.match(pos + 1);
    }
    if (node instanceof RegexNode.CharClass charClass) {
      if (pos >= length) return false;
      if (!classMatches(charClass, input.charAt(pos))) return false;
      return continuation.match(pos + 1);
    }
    if (node instanceof RegexNode.Backref backref) {
      if (!groupSet[backref.index()]) return continuation.match(pos);
      int start = groupStart[backref.index()];
      int end = groupEnd[backref.index()];
      int size = end - start;
      if (pos + size > length) return false;
      for (int i = 0; i < size; i++) {
        if (!charMatches(input.charAt(start + i), input.charAt(pos + i))) return false;
      }
      return continuation.match(pos + size);
    }
    if (node instanceof RegexNode.Assertion assertion) {
      return matchAssertion(assertion.kind(), pos) && continuation.match(pos);
    }
    if (node instanceof RegexNode.Never) {
      return false;
    }
    // An empty match: nothing to consume.
    return continuation.match(pos);
  }

  private boolean matchSequence(List<RegexNode> nodes, int index, int pos, Continuation continuation) {
    if (index == nodes.size()) return continuation.match(pos);
    return match(
        nodes.get(index),
        pos,
        next -> matchSequence(nodes, index + 1, next, continuation));
  }

  /** A capture group, whose extent is restored when the rest of the match fails. */
  private boolean matchCapture(RegexNode.Capture capture, int pos, Continuation continuation) {
    int index = capture.index();
    int savedStart = groupStart[index];
    int savedEnd = groupEnd[index];
    boolean savedSet = groupSet[index];
    boolean result =
        match(
            capture.child(),
            pos,
            end -> {
              groupStart[index] = pos;
              groupEnd[index] = end;
              groupSet[index] = true;
              return continuation.match(end);
            });
    if (result) return true;
    groupStart[index] = savedStart;
    groupEnd[index] = savedEnd;
    groupSet[index] = savedSet;
    return false;
  }

  /** A lookaround assertion: it never consumes input. */
  private boolean matchLook(RegexNode.Look look, int pos, Continuation continuation) {
    boolean matched;
    if (!look.behind()) {
      matched = match(look.child(), pos, ignored -> true);
    } else {
      matched = false;
      // The body must end exactly where the assertion sits, so try every start before it.
      for (int start = pos; start >= 0; start--) {
        if (match(look.child(), start, end -> end == pos)) {
          matched = true;
          break;
        }
      }
    }
    if (look.negative()) {
      if (matched) return false;
    } else if (!matched) {
      return false;
    }
    return continuation.match(pos);
  }

  /**
   * A quantified node, greedy or lazy. Every repetition starts by clearing the capture groups inside
   * the body, and an empty body match cannot extend the loop, which is the runtime's rule for
   * ending one.
   */
  private boolean matchRepeat(RegexNode.Repeat repeat, int pos, Continuation continuation) {
    if (repeat.captureCount() == 0 && isSingleCharacter(repeat.child())) {
      return matchSingleRepeat(
          repeat.child(),
          pos,
          repeat.min(),
          repeat.max(),
          repeat.greedy(),
          continuation);
    }
    int[] savedStart = groupStart.clone();
    int[] savedEnd = groupEnd.clone();
    boolean[] savedSet = groupSet.clone();
    boolean matched = repeat(repeat, pos, 0, continuation);
    if (!matched) {
      System.arraycopy(savedStart, 0, groupStart, 0, savedStart.length);
      System.arraycopy(savedEnd, 0, groupEnd, 0, savedEnd.length);
      System.arraycopy(savedSet, 0, groupSet, 0, savedSet.length);
    }
    return matched;
  }

  private boolean repeat(RegexNode.Repeat repeat, int pos, int count, Continuation continuation) {
    RegexNode child = repeat.child();
    int min = repeat.min();
    int max = repeat.max();
    boolean greedy = repeat.greedy();
    if (count < min) {
      return matchBody(
          repeat,
          child,
          pos,
          next -> {
            if (next == pos) {
              // An empty match satisfies the whole minimum at once: repeating it changes nothing.
              return repeat(repeat, next, min, continuation);
            }
            return repeat(repeat, next, count + 1, continuation);
          });
    }
    if (max != RegexParser.NO_MAX && count >= max) {
      return continuation.match(pos);
    }
    if (greedy) {
      boolean body =
          matchBody(
              repeat,
              child,
              pos,
              next -> {
                if (next == pos) return false; // an empty match cannot extend the loop
                return repeat(repeat, next, count + 1, continuation);
              });
      if (body) return true;
      return continuation.match(pos);
    }
    if (continuation.match(pos)) return true;
    return matchBody(
        repeat,
        child,
        pos,
        next -> {
          if (next == pos) return false;
          return repeat(repeat, next, count + 1, continuation);
        });
  }

  /**
   * One attempt at a quantified body: the capture groups inside it start cleared, and a failed
   * attempt leaves the capture state as it was before it.
   */
  private boolean matchBody(RegexNode.Repeat repeat, RegexNode child, int pos, Continuation onMatch) {
    boolean[] savedSet = groupSet.clone();
    if (repeat.captureCount() > 0) clearCaptures(repeat.firstCapture(), repeat.captureCount());
    boolean matched = match(child, pos, onMatch);
    if (!matched) System.arraycopy(savedSet, 0, groupSet, 0, savedSet.length);
    return matched;
  }

  /** Clears the capture groups a quantified body owns, the way each repetition starts fresh. */
  private void clearCaptures(int firstCapture, int captureCount) {
    for (int index = firstCapture + 1; index <= firstCapture + captureCount; index++) {
      groupSet[index] = false;
    }
  }

  /** The fast path for a body that consumes exactly one code unit. */
  private boolean matchSingleRepeat(RegexNode child, int pos, int min, int max, boolean greedy, Continuation continuation) {
    int room = length - pos;
    int count = 0;
    while (count < room
        && (max == RegexParser.NO_MAX || count < max)
        && matchesOne(child, pos + count)) {
      count++;
    }
    if (count < min) return false;
    if (greedy) {
      for (int n = count; n >= min; n--) {
        if (continuation.match(pos + n)) return true;
      }
      return false;
    }
    for (int n = min; n <= count; n++) {
      if (continuation.match(pos + n)) return true;
    }
    return false;
  }

  private boolean matchesOne(RegexNode node, int pos) {
    if (node instanceof RegexNode.Literal literal) {
      return charMatches(literal.value(), input.charAt(pos));
    }
    if (node instanceof RegexNode.AnyChar) {
      return dotAll || !isLineTerminator(input.charAt(pos));
    }
    if (node instanceof RegexNode.CharClass charClass) {
      return classMatches(charClass, input.charAt(pos));
    }
    return false;
  }

  /** Whether a node always consumes exactly one code unit. */
  private static boolean isSingleCharacter(RegexNode node) {
    return node instanceof RegexNode.Literal
        || node instanceof RegexNode.AnyChar
        || node instanceof RegexNode.CharClass;
  }

  // -------------------------------------------------------------------------------------------------------------------
  // Assertions and characters

  private boolean matchAssertion(RegexNode.Kind kind, int pos) {
    switch (kind) {
      case START:
        return pos == 0 || (multiline && isLineTerminator(input.charAt(pos - 1)));
      case END:
        return pos == length || (multiline && isLineTerminator(input.charAt(pos)));
      case WORD_BOUNDARY:
        return isWordAt(pos - 1) != isWordAt(pos);
      case NOT_WORD_BOUNDARY:
        return isWordAt(pos - 1) == isWordAt(pos);
      default:
        return false;
    }
  }

  private boolean isWordAt(int pos) {
    return pos >= 0 && pos < length && isWordChar(input.charAt(pos));
  }

  private static boolean isWordChar(char c) {
    return (c >= 'a' && c <= 'z')
        || (c >= 'A' && c <= 'Z')
        || (c >= '0' && c <= '9')
        || c == '_';
  }

  private static boolean isLineTerminator(char c) {
    return c == '\n' || c == '\r' || c == '\u2028' || c == '\u2029';
  }

  private boolean charMatches(char pattern, char input) {
    if (pattern == input) return true;
    if (!ignoreCase) return false;
    return canonicalize(pattern) == canonicalize(input);
  }

  /** The runtime's canonicalization, which leaves a character alone when it is not simple. */
  private static int canonicalize(int c) {
    int upper = Character.toUpperCase(c);
    if (c >= 128 && upper < 128) return c;
    if (upper >= 128) return c;
    return upper;
  }

  /**
   * The characters a case-ignoring class range can hold for an input character: itself, its
   * canonical form, and the characters that share that form.
   */
  private int[] caseClass(int c) {
    int canonical = canonicalize(c);
    int lower = Character.toLowerCase(canonical);
    if (canonicalize(lower) != canonical) lower = canonical;
    if (c == canonical) {
      return lower == canonical ? new int[] {c} : new int[] {c, lower};
    }
    if (c == lower) return new int[] {c, canonical};
    return new int[] {c, canonical, lower};
  }

  private boolean classMatches(RegexNode.CharClass charClass, char c) {
    boolean matched = false;
    int[] variants = ignoreCase ? caseClass(c) : null;
    for (RegexNode.Item item : charClass.items()) {
      if (item instanceof RegexNode.Item.Range range) {
        int low = range.low();
        int high = range.high();
        if (!ignoreCase) {
          if (c >= low && c <= high) {
            matched = true;
            break;
          }
        } else {
          boolean inside = false;
          for (int variant : variants) {
            if (variant >= low && variant <= high) {
              inside = true;
              break;
            }
          }
          if (inside) {
            matched = true;
            break;
          }
        }
      } else if (item instanceof RegexNode.Item.Builtin builtin) {
        if (builtinMatches(builtin.kind(), c)) {
          matched = true;
          break;
        }
      }
    }
    return charClass.negated() != matched;
  }

  /** The built-in classes: \d \D \s \S \w \W, all over ASCII. */
  private static boolean builtinMatches(char kind, char c) {
    boolean inside;
    switch (kind) {
      case 'd':
        inside = c >= '0' && c <= '9';
        break;
      case 'D':
        return !(c >= '0' && c <= '9');
      case 's':
        inside = isWhitespace(c);
        break;
      case 'S':
        return !isWhitespace(c);
      case 'w':
        inside = isWordChar(c);
        break;
      case 'W':
        return !isWordChar(c);
      default:
        inside = false;
    }
    return inside;
  }

  /** The runtime's set of whitespace characters, which includes U+00A0 and U+FEFF. */
  private static boolean isWhitespace(char c) {
    switch (c) {
      case ' ':
      case '\t':
      case '\n':
      case '\u000B':
      case '\f':
      case '\r':
      case '\u00A0':
      case '\u1680':
      case '\u2000':
      case '\u2001':
      case '\u2002':
      case '\u2003':
      case '\u2004':
      case '\u2005':
      case '\u2006':
      case '\u2007':
      case '\u2008':
      case '\u2009':
      case '\u200A':
      case '\u2028':
      case '\u2029':
      case '\u202F':
      case '\u205F':
      case '\u3000':
      case '\uFEFF':
        return true;
      default:
        return false;
    }
  }
}
