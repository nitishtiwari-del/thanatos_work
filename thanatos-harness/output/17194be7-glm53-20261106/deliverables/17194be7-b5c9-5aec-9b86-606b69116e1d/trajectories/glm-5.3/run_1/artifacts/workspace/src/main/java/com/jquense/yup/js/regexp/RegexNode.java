// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js.regexp;

import java.util.List;

/**
 * The parsed form of a regular expression pattern, following the ECMAScript grammar with its Annex B
 * extensions (the form the runtime compiles without the u and v flags).
 */
public sealed interface RegexNode {
  /** A choice between alternatives, tried in order. */
  record Alternation(List<RegexNode> branches) implements RegexNode {}

  /** A sequence of nodes that must all match, one after another. */
  record Sequence(List<RegexNode> nodes) implements RegexNode {}

  /**
   * A quantified node, with the minimum and maximum number of repetitions and the range of capture
   * groups inside its body, which every repetition starts by clearing.
   */
  record Repeat(RegexNode child, int min, int max, boolean greedy, int firstCapture, int captureCount)
      implements RegexNode {}

  /** A capture group, numbered from 1 and possibly named. */
  record Capture(int index, String name, RegexNode child) implements RegexNode {}

  /** A lookaround assertion, which matches without consuming input. */
  record Look(RegexNode child, boolean behind, boolean negative) implements RegexNode {}

  /** A literal character. */
  record Literal(char value) implements RegexNode {}

  /** The dot, which matches any character but a line terminator unless the s flag is set. */
  record AnyChar() implements RegexNode {}

  /** A character class, with its ranges and built-in classes. */
  record CharClass(boolean negated, List<Item> items) implements RegexNode {}

  /** A backreference to a capture group. */
  record Backref(int index) implements RegexNode {}

  /** A named backreference, resolved once the whole pattern has been parsed. */
  record NamedBackref(String name) implements RegexNode {}

  /** An assertion about the position in the input. */
  record Assertion(Kind kind) implements RegexNode {}

  /** Matches nothing, ever: the runtime's form for an escape it cannot interpret. */
  record Never() implements RegexNode {}

  /** Matches the empty string. */
  record Empty() implements RegexNode {}

  /** The kinds of position assertion. */
  enum Kind {
    START,
    END,
    WORD_BOUNDARY,
    NOT_WORD_BOUNDARY
  }

  /** One member of a character class: a range or a built-in class. */
  sealed interface Item {
    /** A range of characters, inclusive. */
    record Range(int low, int high) implements Item {}

    /** One of the built-in classes: d D s S w W. */
    record Builtin(char kind) implements Item {}
  }
}
