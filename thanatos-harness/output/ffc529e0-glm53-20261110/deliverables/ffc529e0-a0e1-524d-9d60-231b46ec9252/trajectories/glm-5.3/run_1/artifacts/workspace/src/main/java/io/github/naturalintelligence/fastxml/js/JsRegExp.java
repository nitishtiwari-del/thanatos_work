// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

import io.github.naturalintelligence.fastxml.regex.RegexContext;
import io.github.naturalintelligence.fastxml.regex.RegexNodes;
import io.github.naturalintelligence.fastxml.regex.RegexParser;
import io.github.naturalintelligence.fastxml.regex.RegexSyntaxException;

import java.util.ArrayList;
import java.util.List;
import java.util.Map;

/**
 * A JavaScript regular expression: a pattern with its flags, its lastIndex property and
 * the methods the ported library calls on it, matching the runtime's behaviour for the
 * global and sticky flags' lastIndex handling.
 */
public final class JsRegExp extends JsHost {

  private final String source;
  private final String flags;
  private final boolean global;
  private final boolean ignoreCase;
  private final boolean multiline;
  private final boolean dotAll;
  private final boolean sticky;
  private final RegexNodes.Node root;
  private final int groupCount;
  private final Map<String, Integer> groupNames;

  private JsRegExp(String source, String flags, boolean global, boolean ignoreCase,
      boolean multiline, boolean dotAll, boolean sticky, RegexNodes.Node root,
      int groupCount, Map<String, Integer> groupNames) {
    this.source = source;
    this.flags = flags;
    this.global = global;
    this.ignoreCase = ignoreCase;
    this.multiline = multiline;
    this.dotAll = dotAll;
    this.sticky = sticky;
    this.root = root;
    this.groupCount = groupCount;
    this.groupNames = groupNames;
    setProperty("lastIndex", JsValue.of(0));
  }

  /**
   * Creates the regular expression the RegExp constructor creates, throwing the runtime's
   * syntax error when the pattern or the flags are invalid.
   */
  public static JsRegExp create(String pattern, String flags) {
    boolean global = false;
    boolean ignoreCase = false;
    boolean multiline = false;
    boolean dotAll = false;
    boolean sticky = false;
    String seen = "";
    for (int i = 0; flags != null && i < flags.length(); i++) {
      char c = flags.charAt(i);
      if (seen.indexOf(String.valueOf(c)) >= 0) {
        throw RegexSyntaxException.invalidFlags(flags);
      }
      switch (c) {
        case 'g': global = true; break;
        case 'i': ignoreCase = true; break;
        case 'm': multiline = true; break;
        case 's': dotAll = true; break;
        case 'y': sticky = true; break;
        case 'd': case 'v': case 'u': break;
        default:
          throw RegexSyntaxException.invalidFlags(flags);
      }
      seen += c;
    }
    boolean unicode = flags != null && flags.indexOf('u') >= 0;
    RegexParser.Parsed parsed = RegexParser.parse(pattern, ignoreCase, multiline, dotAll,
        unicode);
    return new JsRegExp(pattern, flags == null ? "" : flags, global, ignoreCase, multiline,
        dotAll, sticky, parsed.root, parsed.groupCount, parsed.groupNames);
  }

  /** Returns the pattern's source text. */
  public String source() {
    return source;
  }

  /** Returns the pattern's flags. */
  public String flags() {
    return flags;
  }

  /** Returns the pattern's lastIndex property as a number. */
  public int lastIndex() {
    return (int) getProperty("lastIndex").toNumber();
  }

  /** Writes the pattern's lastIndex property. */
  public void setLastIndex(int value) {
    setProperty("lastIndex", JsValue.of(value));
  }

  /** Returns the string a RegExp converts to: the pattern between slashes and its flags. */
  public String toDisplayString() {
    return "/" + source + "/" + flags;
  }

  /** Returns the number of capture groups the pattern has. */
  public int groupCount() {
    return groupCount;
  }

  /** Returns the names of the pattern's capture groups. */
  public Map<String, Integer> groupNames() {
    return groupNames;
  }

  /** Returns true when the pattern has the global flag. */
  public boolean isGlobal() {
    return global;
  }

  // ------------------------------------------------------------------
  // Matching
  // ------------------------------------------------------------------

  /** Returns the match array of a match at or after the start, or null when there is none. */
  private int[] findMatch(String input, int start, boolean anchored) {
    if (start < 0) {
      start = 0;
    }
    for (int from = Math.min(start, input.length()); from <= input.length(); from++) {
      int[] match = matchAt(input, from);
      if (match != null) {
        return match;
      }
      if (anchored) {
        return null;
      }
    }
    return null;
  }

  /** Returns the match array of a match exactly at the position, or null when there is none. */
  private int[] matchAt(String input, int from) {
    RegexContext context = new RegexContext(input, groupCount, from);
    boolean matched = root.match(context, from, (c, p) -> {
      int[] marks = c.captures();
      int[] result = new int[marks.length + 2];
      result[0] = from;
      result[1] = p;
      System.arraycopy(marks, 0, result, 2, marks.length);
      c.storeMatch(result);
      return true;
    });
    return matched ? context.takeMatch() : null;
  }

  /** Returns true when the pattern matched, updating lastIndex as the runtime does. */
  public boolean test(String input) {
    int start = (global || sticky) ? lastIndex() : 0;
    int[] match = findMatch(input, start, sticky);
    if (match == null) {
      if (global || sticky) {
        setLastIndex(0);
      }
      return false;
    }
    if (global || sticky) {
      setLastIndex(match[1]);
    }
    return true;
  }

  /** Returns the runtime's exec result for the input, or null when there is no match. */
  public JsArray exec(String input) {
    int start = (global || sticky) ? lastIndex() : 0;
    int[] match = findMatch(input, start, sticky);
    if (match == null) {
      if (global || sticky) {
        setLastIndex(0);
      }
      return null;
    }
    if (global || sticky) {
      setLastIndex(match[1]);
    }
    return matchArray(match, input);
  }

  /** Returns the matches of String.prototype.match with this pattern. */
  public JsValue match(String input) {
    if (global) {
      setLastIndex(0);
      JsArray all = JsValue.array();
      int search = 0;
      while (search <= input.length()) {
        int[] match = findMatch(input, search, false);
        if (match == null) {
          break;
        }
        all.push(JsValue.of(input.substring(match[0], match[1])));
        search = match[1] == match[0] ? match[1] + 1 : match[1];
      }
      return all.isEmpty() ? JsValue.NULL : all;
    }
    int saved = lastIndex();
    JsArray result = exec(input);
    if (!global) {
      setLastIndex(saved);
    }
    return result == null ? JsValue.NULL : result;
  }

  /** Returns the index of the first match, or -1 when there is none. */
  public int search(String input) {
    int saved = lastIndex();
    setLastIndex(0);
    int[] match = findMatch(input, 0, false);
    setLastIndex(saved);
    return match == null ? -1 : match[0];
  }

  /** Returns the result of String.prototype.replace with this pattern and replacement. */
  public String replace(String input, String replacement) {
    StringBuilder sb = new StringBuilder();
    int saved = lastIndex();
    setLastIndex(0);
    int lastEnd = 0;
    int search = 0;
    while (search <= input.length()) {
      int[] match = findMatch(input, search, false);
      if (match == null) {
        break;
      }
      sb.append(input, lastEnd, match[0]);
      sb.append(expandReplacement(replacement, match, input));
      lastEnd = match[1];
      if (!global) {
        break;
      }
      if (match[1] == match[0]) {
        if (match[1] < input.length()) {
          sb.append(input.charAt(match[1]));
        }
        lastEnd = match[1] + 1;
      }
      search = match[1] == match[0] ? match[1] + 1 : match[1];
    }
    setLastIndex(saved);
    sb.append(input, Math.min(lastEnd, input.length()), input.length());
    return sb.toString();
  }

  /** Expands the $ substitutions of a replacement string, as the runtime does. */
  private String expandReplacement(String replacement, int[] match, String input) {
    StringBuilder sb = new StringBuilder();
    int length = replacement.length();
    for (int i = 0; i < length; i++) {
      char c = replacement.charAt(i);
      if (c != '$' || i + 1 >= length) {
        sb.append(c);
        continue;
      }
      char next = replacement.charAt(i + 1);
      if (next >= '0' && next <= '9') {
        int number = next - '0';
        boolean twoDigits = false;
        if (i + 2 < length && number > 0) {
          int second = replacement.charAt(i + 2) - '0';
          if (second >= 0 && second <= 9 && number * 10 + second <= groupCount) {
            number = number * 10 + second;
            twoDigits = true;
          }
        }
        if (number <= groupCount) {
          if (number == 0) {
            sb.append(input, match[0], match[1]);
          } else {
            int start = match[2 + number * 2];
            int end = match[3 + number * 2];
            sb.append(start < 0 || end < 0 ? "" : input.substring(start, end));
          }
          i += twoDigits ? 2 : 1;
          continue;
        }
        sb.append('$');
        continue;
      }
      switch (next) {
        case '$':
          sb.append('$');
          i++;
          break;
        case '&':
          sb.append(input, match[0], match[1]);
          i++;
          break;
        case '`':
          sb.append(input, 0, match[0]);
          i++;
          break;
        case '\'':
          sb.append(input, match[1], input.length());
          i++;
          break;
        default:
          sb.append('$');
          break;
      }
    }
    return sb.toString();
  }

  /** Returns the pieces of String.prototype.split with this pattern as the separator. */
  public List<String> split(String input, int limit) {
    List<String> pieces = new ArrayList<>();
    if (limit == 0) {
      return pieces;
    }
    int lastEnd = 0;
    int search = 0;
    while (search <= input.length()) {
      int[] match = findMatch(input, search, false);
      if (match == null) {
        break;
      }
      if (match[1] == match[0] && match[0] == lastEnd) {
        search = match[0] + 1;
        if (search > input.length()) {
          break;
        }
        continue;
      }
      pieces.add(input.substring(lastEnd, match[0]));
      if (pieces.size() >= limit) {
        return pieces;
      }
      for (int group = 1; group <= groupCount; group++) {
        int start = match[2 + group * 2];
        int end = match[3 + group * 2];
        if (start < 0 || end < 0) {
          pieces.add(null);
        } else {
          pieces.add(input.substring(start, end));
        }
        if (pieces.size() >= limit) {
          return pieces;
        }
      }
      lastEnd = match[1];
      search = match[1] == match[0] ? match[1] + 1 : match[1];
    }
    pieces.add(input.substring(Math.min(lastEnd, input.length())));
    return pieces;
  }

  /** Builds the match array the runtime's exec and match return. */
  private JsArray matchArray(int[] match, String input) {
    JsArray result = JsValue.array();
    result.push(JsValue.of(input.substring(match[0], match[1])));
    for (int i = 1; i <= groupCount; i++) {
      int start = match[2 + i * 2];
      int end = match[3 + i * 2];
      result.push(start < 0 || end < 0 ? JsValue.UNDEFINED
          : JsValue.of(input.substring(start, end)));
    }
    result.set("index", JsValue.of((double) match[0]));
    result.set("input", JsValue.of(input));
    if (groupNames.isEmpty()) {
      result.set("groups", JsValue.UNDEFINED);
    } else {
      JsObject groups = JsValue.object();
      for (Map.Entry<String, Integer> entry : groupNames.entrySet()) {
        int index = entry.getValue();
        int start = match[2 + index * 2];
        int end = match[3 + index * 2];
        groups.set(entry.getKey(), start < 0 || end < 0 ? JsValue.UNDEFINED
            : JsValue.of(input.substring(start, end)));
      }
      result.set("groups", groups);
    }
    return result;
  }
}
