// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import com.jquense.yup.js.regex.Pattern;

import java.util.ArrayList;
import java.util.List;

/**
 * A JavaScript {@code RegExp} value: the compiled pattern, the flag bits the operations need, and
 * {@code lastIndex}, which {@code test} and {@code exec} advance with the global and sticky flags as the
 * specification prescribes.
 */
public final class JsRegExp implements HasOwnKeys {
  private final String source;
  private final String flags;
  private final Pattern pattern;
  private int lastIndex;

  private JsRegExp(String source, String flags, Pattern pattern) {
    this.source = source;
    this.flags = flags;
    this.pattern = pattern;
  }

  /** The RegExp constructor: the flags validated and sorted, the pattern compiled or its SyntaxError thrown. */
  public static JsRegExp create(String source, String flags) {
    String given = flags == null ? "" : flags;
    String sorted = sortFlags(given);
    return new JsRegExp(source, sorted, Pattern.compile(source, sorted));
  }

  /** The flags of the constructor: sorted as the flags property prints them, with an unknown flag rejected. */
  private static String sortFlags(String flags) {
    for (int i = 0; i < flags.length(); i++) {
      if ("dgimsuvy".indexOf(flags.charAt(i)) < 0) {
        throw JsThrow.syntaxError("Invalid flags supplied to RegExp constructor '" + flags + "'");
      }
      if (flags.indexOf(flags.charAt(i)) != i) {
        throw JsThrow.syntaxError("Invalid flags supplied to RegExp constructor '" + flags + "'");
      }
    }
    if (flags.indexOf('u') >= 0 && flags.indexOf('v') >= 0) {
      throw JsThrow.syntaxError("Invalid flags supplied to RegExp constructor '" + flags + "'");
    }
    StringBuilder out = new StringBuilder();
    for (char c : new char[] {'d', 'g', 'i', 'm', 's', 'u', 'v', 'y'}) {
      if (flags.indexOf(c) >= 0) {
        out.append(c);
      }
    }
    return out.toString();
  }

  /** The pattern as the source getter prints it: empty as (?:), a bare '/' and line terminators escaped. */
  public String source() {
    if (source.isEmpty()) {
      return "(?:)";
    }
    StringBuilder sb = new StringBuilder();
    for (int i = 0; i < source.length(); i++) {
      char c = source.charAt(i);
      if (c == '\\') {
        sb.append(c);
        if (i + 1 < source.length()) {
          sb.append(source.charAt(++i));
        }
        continue;
      }
      switch (c) {
        case '/': sb.append("\\/"); break;
        case '\n': sb.append("\\n"); break;
        case '\r': sb.append("\\r"); break;
        case '\u2028': sb.append("\\u2028"); break;
        case '\u2029': sb.append("\\u2029"); break;
        default: sb.append(c); break;
      }
    }
    return sb.toString();
  }

  /** The flags property, in sorted order. */
  public String flags() {
    return flags;
  }

  public boolean global() {
    return flags.indexOf('g') >= 0;
  }

  public boolean sticky() {
    return flags.indexOf('y') >= 0;
  }

  public int lastIndex() {
    return lastIndex;
  }

  public void setLastIndex(int value) {
    lastIndex = value;
  }

  /** A fresh match of the whole subject, as String.prototype's methods look for one. */
  public Result find(String input) {
    Pattern.Match match = pattern.match(input, 0, false);
    return match == null ? null : result(match, input);
  }

  /**
   * RegExp.prototype.exec: from lastIndex with the global or sticky flags, or from the start otherwise, with
   * lastIndex updated as the specification does.
   */
  public Result exec(String input) {
    boolean anchored = global() || sticky();
    int from = anchored ? lastIndex : 0;
    if (from > input.length()) {
      if (anchored) {
        lastIndex = 0;
      }
      return null;
    }
    Pattern.Match match = pattern.match(input, from, sticky());
    if (match == null) {
      if (anchored) {
        lastIndex = 0;
      }
      return null;
    }
    if (anchored) {
      lastIndex = match.end();
    }
    return result(match, input);
  }

  private Result result(Pattern.Match match, String input) {
    List<Object> captures = new ArrayList<>();
    captures.add(match.text());
    for (int g = 1; g <= pattern.groupCount(); g++) {
      String text = match.groupText(g);
      captures.add(text == null ? Undefined.VALUE : text);
    }
    return new Result(input, match.start(), match.end(), captures);
  }

  /** RegExp.prototype.test. */
  public boolean test(Object value) {
    return exec(Js.toString(value)) != null;
  }

  /** String.prototype.match with a global pattern: every match's text, in order. */
  public java.util.List<String> matchAll(String input) {
    java.util.List<String> matches = new java.util.ArrayList<>();
    int search = 0;
    while (search <= input.length()) {
      Pattern.Match match = pattern.match(input, search, false);
      if (match == null) {
        break;
      }
      matches.add(input.substring(match.start(), match.end()));
      search = match.start() == match.end() ? match.end() + 1 : match.end();
    }
    return matches;
  }

  /** String.prototype.search with a regular expression. */
  public int search(String input) {
    Result result = find(input);
    return result == null ? -1 : result.start();
  }

  /** RegExp.prototype.toString. */
  public String regExpToString() {
    return "/" + source() + "/" + flags;
  }

  /**
   * String.prototype.replace with this pattern and a replacement string, with '$' substitution as the
   * specification does.
   */
  public String replace(String input, String replacement) {
    StringBuilder out = new StringBuilder();
    int last = 0;
    boolean global = global();
    int search = global ? lastIndex : 0;
    while (search <= input.length()) {
      Pattern.Match match = pattern.match(input, search, false);
      if (match == null) {
        break;
      }
      int start = match.start();
      int end = match.end();
      out.append(input, last, start);
      out.append(substitute(match, input, replacement));
      if (end == start) {
        if (end < input.length()) {
          out.append(input.charAt(end));
          last = end + 1;
        } else {
          last = end;
        }
      } else {
        last = end;
      }
      if (!global) {
        break;
      }
      search = end == start ? end + 1 : end;
    }
    out.append(input, last, input.length());
    if (global) {
      lastIndex = 0;
    }
    return out.toString();
  }

  /**
   * String.prototype.replace with this pattern and a function, which receives the match, the captures, the
   * offset and the whole string, and whose return value replaces the match.
   */
  public String replace(String input, JsFunction replacer) {
    StringBuilder out = new StringBuilder();
    int last = 0;
    boolean global = global();
    int search = global ? lastIndex : 0;
    while (search <= input.length()) {
      Pattern.Match match = pattern.match(input, search, false);
      if (match == null) {
        break;
      }
      int start = match.start();
      int end = match.end();
      out.append(input, last, start);
      List<Object> args = new ArrayList<>();
      args.add(input.substring(start, end));
      for (int g = 1; g <= pattern.groupCount(); g++) {
        String text = match.groupText(g);
        args.add(text == null ? Undefined.VALUE : text);
      }
      args.add((double) start);
      args.add(input);
      Object replacement = Js.callFunction(replacer, Undefined.VALUE, args);
      out.append(Js.toString(replacement));
      if (end == start) {
        if (end < input.length()) {
          out.append(input.charAt(end));
          last = end + 1;
        } else {
          last = end;
        }
      } else {
        last = end;
      }
      if (!global) {
        break;
      }
      search = end == start ? end + 1 : end;
    }
    out.append(input, last, input.length());
    if (global) {
      lastIndex = 0;
    }
    return out.toString();
  }

  /** The '$' substitutions of a replacement string. */
  private String substitute(Pattern.Match match, String input, String replacement) {
    if (replacement.indexOf('$') < 0) {
      return replacement;
    }
    StringBuilder out = new StringBuilder();
    for (int i = 0; i < replacement.length(); i++) {
      char c = replacement.charAt(i);
      if (c != '$' || i + 1 >= replacement.length()) {
        out.append(c);
        continue;
      }
      char next = replacement.charAt(i + 1);
      if (next == '<') {
        int close = replacement.indexOf('>', i + 2);
        if (close >= 0) {
          String name = replacement.substring(i + 2, close);
          int group = pattern.namedGroup(name);
          if (group > 0) {
            String text = match.groupText(group);
            if (text != null) {
              out.append(text);
            }
          }
          i = close;
          continue;
        }
        out.append(c);
        continue;
      }
      switch (next) {
        case '$':
          out.append('$');
          i++;
          break;
        case '&':
          out.append(input, match.start(), match.end());
          i++;
          break;
        case '`':
          out.append(input, 0, match.start());
          i++;
          break;
        case '\'':
          out.append(input, match.end(), input.length());
          i++;
          break;
        default:
          if (next >= '1' && next <= '9') {
            int group = next - '0';
            int digits = 1;
            if (i + 2 < replacement.length() && replacement.charAt(i + 2) >= '1'
                && replacement.charAt(i + 2) <= '9') {
              int twoDigits = group * 10 + (replacement.charAt(i + 2) - '0');
              if (twoDigits >= 1 && twoDigits <= pattern.groupCount()) {
                group = twoDigits;
                digits = 2;
              }
            }
            if (group >= 1 && group <= pattern.groupCount()) {
              String text = match.groupText(group);
              if (text != null) {
                out.append(text);
              }
              i += digits;
              break;
            }
          }
          out.append(c);
          break;
      }
    }
    return out.toString();
  }

  /** One match of exec: the matched text, its position and the capture texts. */
  public static final class Result {
    private final String input;
    private final int start;
    private final int end;
    private final List<Object> captures;

    Result(String input, int start, int end, List<Object> captures) {
      this.input = input;
      this.start = start;
      this.end = end;
      this.captures = captures;
    }

    public int start() {
      return start;
    }

    public int end() {
      return end;
    }

    public String text() {
      return input.substring(start, end);
    }

    public List<Object> captures() {
      return captures;
    }

    /** The exec result array, with the index and input properties. */
    public JsArray toArray() {
      JsArray array = new JsArray();
      for (Object capture : captures) {
        array.push(capture);
      }
      return array;
    }
  }

  @Override
  public List<String> keys() {
    return List.of("lastIndex");
  }

  @Override
  public Object own(String key) {
    return "lastIndex".equals(key) ? (double) lastIndex : Undefined.VALUE;
  }

  @Override
  public String toString() {
    return regExpToString();
  }
}
