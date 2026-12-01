/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js.regexp;

import java.util.Map;

/**
 * The result of one successful match: what {@code RegExp.prototype.exec} returns.
 *
 * @param index where the match starts
 * @param end where the match ends
 * @param groups the whole match followed by each capturing group, null for a group that did not
 *     take part in the match
 * @param input the string that was matched
 * @param groupNames the number of each named capturing group
 */
public record MatchResult(int index, int end, String[] groups, String input,
    Map<String, Integer> groupNames) {

  /**
   * The text of the whole match.
   *
   * @return the matched text
   */
  public String matched() {
    return groups[0];
  }

  /**
   * The text of one capturing group.
   *
   * @param number the group number, 0 for the whole match
   * @return the captured text, or null when the group did not take part
   */
  public String group(int number) {
    return number >= 0 && number < groups.length ? groups[number] : null;
  }

  /**
   * The number of capturing groups, not counting the whole match.
   *
   * @return the group count
   */
  public int groupCount() {
    return groups.length - 1;
  }
}
