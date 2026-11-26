/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js.regex;

import java.util.Arrays;

/** The state of one attempt to match a pattern against an input string. */
public final class Matcher {
  final String input;
  final boolean ignoreCase;
  final boolean multiline;
  final boolean dotAll;
  final int[] captures;

  /** A fresh state for one match attempt. */
  public static Matcher create(String input, int captureCount, boolean ignoreCase,
      boolean multiline, boolean dotAll) {
    return new Matcher(input, captureCount, ignoreCase, multiline, dotAll);
  }

  /** The capture positions, as pairs of start and end indexes. */
  public int[] capturesCopy() {
    return captures.clone();
  }

  private Matcher(String input, int captureCount, boolean ignoreCase, boolean multiline,
      boolean dotAll) {
    this.input = input;
    this.ignoreCase = ignoreCase;
    this.multiline = multiline;
    this.dotAll = dotAll;
    this.captures = new int[2 * (captureCount + 1)];
    Arrays.fill(this.captures, -1);
  }

  int[] saveCaptures() {
    return captures.clone();
  }

  void restoreCaptures(int[] saved) {
    System.arraycopy(saved, 0, captures, 0, captures.length);
  }

  /** Forgets the groups of a quantified body, as each iteration of a quantifier does. */
  void clearCaptures(int first, int last) {
    for (int index = first; index <= last; index++) {
      if (2 * index + 1 < captures.length) {
        captures[2 * index] = -1;
        captures[2 * index + 1] = -1;
      }
    }
  }

  /** Runs a pattern at one position; returns the end position, or -1 when it does not match. */
  public static int run(Node root, Matcher state, int start) {
    int[] end = {-1};
    boolean matched = root.match(state, start, 1, position -> {
      end[0] = position;
      return true;
    });
    return matched ? end[0] : -1;
  }
}
