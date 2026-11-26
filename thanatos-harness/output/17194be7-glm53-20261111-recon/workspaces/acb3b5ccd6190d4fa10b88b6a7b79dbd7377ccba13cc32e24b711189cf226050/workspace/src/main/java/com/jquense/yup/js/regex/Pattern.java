// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js.regex;

/**
 * A compiled regular expression pattern: the entry point of this package, which compiles the JavaScript
 * dialect with the Annex B grammar V8 accepts and matches it against a subject.
 */
public final class Pattern {
  private final RegExpNode node;

  private Pattern(RegExpNode node) {
    this.node = node;
  }

  /** Compiles a pattern, or throws the SyntaxError the RegExp constructor throws for it. */
  public static Pattern compile(String source, String flags) {
    return new Pattern(RegExpParser.compile(source, flags));
  }

  /** The number of capture groups, which the captures of a match are sized by. */
  public int groupCount() {
    return node.groups;
  }

  /** The number of the capture group with this name, or -1 when the pattern has none. */
  public int namedGroup(String name) {
    Integer number = node.namedGroups.get(name);
    return number == null ? -1 : number;
  }

  public boolean ignoreCase() {
    return node.ignoreCase;
  }

  public boolean multiline() {
    return node.multiline;
  }

  /**
   * One match of a subject: the whole match and the capture groups, with -1 spans for the groups that did not
   * participate.
   */
  public static final class Match {
    private final String input;
    private final int[] starts;
    private final int[] ends;

    Match(String input, int[] starts, int[] ends) {
      this.input = input;
      this.starts = starts;
      this.ends = ends;
    }

    public int start() {
      return starts[0];
    }

    public int end() {
      return ends[0];
    }

    public String text() {
      return input.substring(starts[0], ends[0]);
    }

    public int groupStart(int group) {
      return starts[group];
    }

    public int groupEnd(int group) {
      return ends[group];
    }

    public String groupText(int group) {
      int start = starts[group];
      return start < 0 ? null : input.substring(start, ends[group]);
    }

    /** The capture texts, with null for the groups that did not participate. */
    public String[] groups() {
      String[] out = new String[starts.length - 1];
      for (int g = 1; g < starts.length; g++) {
        out[g - 1] = groupText(g);
      }
      return out;
    }
  }

  /**
   * Matches from a position, or anywhere at or after it; the sticky flag holds the position. The returned
   * match holds the capture spans, or null when the pattern does not match.
   */
  public Match match(String input, int from, boolean sticky) {
    RegExpMatcher matcher = new RegExpMatcher(input, node, node.groups);
    int end = matcher.match(from, sticky);
    if (end < 0) {
      return null;
    }
    int[] starts = new int[node.groups + 1];
    int[] ends = new int[node.groups + 1];
    for (int g = 0; g <= node.groups; g++) {
      starts[g] = matcher.groupStart(g);
      ends[g] = matcher.groupEnd(g);
    }
    return new Match(input, starts, ends);
  }
}
