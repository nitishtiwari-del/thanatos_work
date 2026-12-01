/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js.regexp;

/** The state of one attempt to match a regular expression against an input. */
final class RegExpState {

  final String input;
  final int[] captures;
  final boolean ignoreCase;
  final boolean multiline;

  RegExpState(String input, int captureCount, boolean ignoreCase, boolean multiline) {
    this.input = input;
    this.captures = new int[2 * (captureCount + 1)];
    for (int i = 0; i < captures.length; i++) {
      captures[i] = -1;
    }
    this.ignoreCase = ignoreCase;
    this.multiline = multiline;
  }
}
