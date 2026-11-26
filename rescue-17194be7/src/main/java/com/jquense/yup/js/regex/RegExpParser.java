// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js.regex;

import com.jquense.yup.js.JsThrow;

/**
 * The Annex B parser of the JavaScript regular expression dialect: permissive escapes, octal numbers,
 * named and numbered backreferences, lookbehind assertions that match in reverse, and the V8 error
 * messages for the syntax it refuses.
 */
final class RegExpParser {
  private final String pattern;
  private final String flags;
  private final boolean ignoreCase;
  private int pos;
  private int totalGroups = -1;
  private final java.util.Map<String, Integer> groupByName = new java.util.HashMap<>();
  private final java.util.Map<String, Integer> namedGroups = new java.util.HashMap<>();
  private boolean failedControl;
  private int groups;

  private RegExpParser(String pattern, String flags, boolean ignoreCase) {
    this.pattern = pattern;
    this.flags = flags;
    this.ignoreCase = ignoreCase;
  }

  /** Parses the pattern, or throws the SyntaxError V8 throws, with its message. */
  /** Compiles a pattern, or throws the SyntaxError the RegExp constructor throws for it. */
  static RegExpNode compile(String pattern, String flags) {
    return parse(pattern, flags);
  }

  static RegExpNode parse(String pattern, String flags) {
    RegExpParser parser = new RegExpParser(pattern, flags, flags.indexOf('i') >= 0);
    parser.scanNamedGroups();
    RegExpNode.Disjunction root = parser.parseDisjunction();
    if (!parser.atEnd()) {
      throw parser.error("Unmatched ')'");
    }
    return new RegExpNode(root, parser.groups, java.util.Collections.unmodifiableMap(parser.groupByName), flags);
  }

  private RuntimeException error(String message) {
    return JsThrow.syntaxError(
        "Invalid regular expression: /" + escapedSource() + "/" + flags + ": " + message);
  }

  /** The pattern as the source getter prints it: '/' and the line terminators escaped. */
  private String escapedSource() {
    if (pattern.isEmpty()) {
      return "(?:)";
    }
    StringBuilder sb = new StringBuilder();
    for (int i = 0; i < pattern.length(); i++) {
      char c = pattern.charAt(i);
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

  private char peek() {
    return pattern.charAt(pos);
  }

  private boolean atEnd() {
    return pos >= pattern.length();
  }

  /** Counts the capture groups of the whole pattern, which decides a decimal escape's meaning. */
  private int countGroups() {
    int count = 0;
    int i = 0;
    int n = pattern.length();
    while (i < n) {
      char c = pattern.charAt(i);
      if (c == '\\') {
        i += 2;
        continue;
      }
      if (c == '[') {
        i++;
        if (i < n && pattern.charAt(i) == '^') {
          i++;
        }
        while (i < n && pattern.charAt(i) != ']') {
          if (pattern.charAt(i) == '\\') {
            i++;
          }
          i++;
        }
        i++;
        continue;
      }
      if (c == '(' && isCaptureStart(i)) {
        count++;
      }
      i++;
    }
    return count;
  }

  /** Whether the '(' at an index opens a capture group. */
  private boolean isCaptureStart(int i) {
    int n = pattern.length();
    if (i + 1 >= n || pattern.charAt(i + 1) != '?') {
      return true;
    }
    if (i + 2 >= n) {
      return false;
    }
    char kind = pattern.charAt(i + 2);
    if (kind == '=' || kind == '!') {
      return false;
    }
    if (kind == '<') {
      return i + 3 < n && pattern.charAt(i + 3) != '=' && pattern.charAt(i + 3) != '!';
    }
    return false;
  }

  /** Collects the named capture groups of the whole pattern, which the named references resolve against. */
  private void scanNamedGroups() {
    int i = 0;
    int n = pattern.length();
    int count = 0;
    while (i < n) {
      char c = pattern.charAt(i);
      if (c == '\\') {
        i += 2;
        continue;
      }
      if (c == '[') {
        i++;
        if (i < n && pattern.charAt(i) == '^') {
          i++;
        }
        while (i < n && pattern.charAt(i) != ']') {
          if (pattern.charAt(i) == '\\') {
            i++;
          }
          i++;
        }
        i++;
        continue;
      }
      if (c == '(' && isCaptureStart(i)) {
        count++;
        if (i + 2 < n && pattern.charAt(i + 2) == '<' && (i + 3 >= n
            || (pattern.charAt(i + 3) != '=' && pattern.charAt(i + 3) != '!'))) {
          int start = i + 3;
          int end = start;
          while (end < n && pattern.charAt(end) != '>') {
            end++;
          }
          if (end < n && end > start) {
            String name = pattern.substring(start, end);
            if (!namedGroups.containsKey(name)) {
              namedGroups.put(name, count);
            }
          }
        }
      }
      i++;
    }
  }

  private RegExpNode.Disjunction parseDisjunction() {
    RegExpNode.Disjunction disjunction = new RegExpNode.Disjunction();
    disjunction.alternatives.add(parseAlternative());
    while (!atEnd() && peek() == '|') {
      pos++;
      disjunction.alternatives.add(parseAlternative());
    }
    return disjunction;
  }

  private RegExpNode.Sequence parseAlternative() {
    RegExpNode.Sequence sequence = new RegExpNode.Sequence();
    while (!atEnd() && peek() != '|' && peek() != ')') {
      sequence.terms.add(parseTerm());
    }
    return sequence;
  }

  /** One term: an assertion or an atom, with the quantifier it carries. */
  private RegExpNode.Term parseTerm() {
    char c = peek();
    switch (c) {
      case '^':
        pos++;
        return rejectQuantifier(new RegExpNode.StartAtom(false));
      case '$':
        pos++;
        return rejectQuantifier(new RegExpNode.EndAtom(false));
      case '\\':
        if (pos + 1 < pattern.length() && (pattern.charAt(pos + 1) == 'b'
            || pattern.charAt(pos + 1) == 'B')) {
          boolean negated = pattern.charAt(pos + 1) == 'B';
          pos += 2;
          return rejectQuantifier(new RegExpNode.WordBoundaryAtom(negated, false));
        }
        break;
      case '(': {
        int before = groups;
        RegExpNode.Node assertion = tryParseAssertion();
        if (assertion != null) {
          if (assertion instanceof RegExpNode.LookbehindAtom) {
            return rejectLookbehindQuantifier((RegExpNode.LookbehindAtom) assertion);
          }
          return parseQuantifier(assertion, before);
        }
        break;
      }
      default:
        break;
    }
    int before = groups;
    return parseQuantifier(parseAtom(), before);
  }

  /** An assertion that cannot be quantified, or the "Nothing to repeat" V8 reports. */
  private RegExpNode.Term rejectQuantifier(RegExpNode.Node atom) {
    if (!atEnd() && isQuantifierStart()) {
      throw error("Nothing to repeat");
    }
    return new RegExpNode.Term(atom, 1, 1, true, false);
  }

  /** A lookbehind cannot be quantified, or the "Invalid quantifier" V8 reports. */
  private RegExpNode.Term rejectLookbehindQuantifier(RegExpNode.LookbehindAtom assertion) {
    if (!atEnd() && isQuantifierStart()) {
      throw error("Invalid quantifier");
    }
    return new RegExpNode.Term(assertion, 1, 1, true, false);
  }

  private boolean isQuantifierStart() {
    char c = peek();
    if (c == '?' || c == '*' || c == '+') {
      return true;
    }
    if (c == '{') {
      int save = pos;
      int[] bounds = parseBracesQuantifier();
      pos = save;
      return bounds != null;
    }
    return false;
  }

  /** Parses the lookahead and lookbehind assertions, or null when this is not an assertion. */
  private RegExpNode.Node tryParseAssertion() {
    if (peek() != '(') {
      return null;
    }
    if (pattern.startsWith("(?=", pos)) {
      pos += 3;
      RegExpNode.Node body = parseDisjunction();
      expectClose();
      return new RegExpNode.LookaheadAtom(body, false, false);
    }
    if (pattern.startsWith("(?!", pos)) {
      pos += 3;
      RegExpNode.Node body = parseDisjunction();
      expectClose();
      return new RegExpNode.LookaheadAtom(body, true, false);
    }
    if (pattern.startsWith("(?<=", pos)) {
      pos += 4;
      RegExpNode.Node body = parseDisjunction();
      expectClose();
      return new RegExpNode.LookbehindAtom(body.reverse(), false, false);
    }
    if (pattern.startsWith("(?<!", pos)) {
      pos += 4;
      RegExpNode.Node body = parseDisjunction();
      expectClose();
      return new RegExpNode.LookbehindAtom(body.reverse(), true, false);
    }
    return null;
  }

  private void expectClose() {
    if (atEnd() || peek() != ')') {
      throw error("Unterminated group");
    }
    pos++;
  }

  private RegExpNode.Node parseAtom() {
    char c = peek();
    switch (c) {
      case '.':
        pos++;
        return new RegExpNode.DotAtom(false);
      case '[':
        return parseClass();
      case '(':
        return parseGroup();
      case '\\':
        return parseAtomEscape();
      case '*':
      case '+':
      case '?':
        throw error("Nothing to repeat");
      case '{':
        if (isQuantifierStart()) {
          throw error("Nothing to repeat");
        }
        pos++;
        return new RegExpNode.CharacterAtom('{', false);
      case ')':
        throw error("Unmatched ')'");
      default:
        pos++;
        return new RegExpNode.CharacterAtom(c, false);
    }
  }

  /** Parses a group: a capture group, a non-capturing group or a named capture group. */
  private RegExpNode.Node parseGroup() {
    if (pattern.startsWith("(?:", pos)) {
      pos += 3;
      RegExpNode.Node body = parseDisjunction();
      expectClose();
      return new RegExpNode.GroupAtom(body, 0, false);
    }
    boolean named = pattern.startsWith("(?<", pos) && !pattern.startsWith("(?<=", pos)
        && !pattern.startsWith("(?<!", pos);
    int open = pos;
    if (named) {
      pos += 3;
      int start = pos;
      if (atEnd() || !isNameStart(peek())) {
        throw error("Invalid capture group name");
      }
      while (!atEnd() && isNamePart(peek())) {
        pos++;
      }
      if (atEnd() || peek() != '>') {
        throw error("Invalid capture group name");
      }
      String name = pattern.substring(start, pos);
      pos++;
      int number = countGroupsBefore(open) + 1;
      if (groupByName.containsKey(name)) {
        throw error("Duplicate capture group name");
      }
      groupByName.put(name, number);
      groups = Math.max(groups, number);
      RegExpNode.Node body = parseDisjunction();
      expectClose();
      return new RegExpNode.GroupAtom(body, number, false);
    }
    if (pattern.startsWith("(?", pos)) {
      throw error("Invalid group");
    }
    pos++;
    int number = countGroupsBefore(open) + 1;
    groups = Math.max(groups, number);
    RegExpNode.Node body = parseDisjunction();
    expectClose();
    return new RegExpNode.GroupAtom(body, number, false);
  }

  /** The number of capture groups that open before an index in the pattern. */
  private int countGroupsBefore(int index) {
    int count = 0;
    int i = 0;
    int n = pattern.length();
    while (i < index && i < n) {
      char c = pattern.charAt(i);
      if (c == '\\') {
        i += 2;
        continue;
      }
      if (c == '[') {
        i++;
        if (i < n && pattern.charAt(i) == '^') {
          i++;
        }
        while (i < n && pattern.charAt(i) != ']') {
          if (pattern.charAt(i) == '\\') {
            i++;
          }
          i++;
        }
        continue;
      }
      if (c == '(' && isCaptureStart(i)) {
        count++;
      }
      i++;
    }
    return count;
  }

  private boolean isNameStart(char c) {
    return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '$' || c == '_'
        || Character.isLetter(c);
  }

  private boolean isNamePart(char c) {
    return isNameStart(c) || (c >= '0' && c <= '9');
  }

  /** An atom from a backslash: class escapes, control characters, backreferences and identity escapes. */
  private RegExpNode.Node parseAtomEscape() {
    pos++;
    if (atEnd()) {
      throw error("\\ at end of pattern");
    }
    char c = peek();
    if (isClassEscape(c)) {
      pos++;
      return classEscape(c);
    }
    if (c == 'k') {
      return parseNamedBackreference();
    }
    if (c >= '0' && c <= '9') {
      Escaped escape = parseDecimalEscape(false);
      if (escape.backreference > 0) {
        return new RegExpNode.BackreferenceAtom(escape.backreference, false);
      }
      return new RegExpNode.CharacterAtom(escape.value, false);
    }
    char value = parseCharacterEscape();
    if (failedControl) {
      failedControl = false;
      return new RegExpNode.NeverAtom();
    }
    return new RegExpNode.CharacterAtom(value, false);
  }

  private boolean isClassEscape(char c) {
    return c == 'd' || c == 'D' || c == 's' || c == 'S' || c == 'w' || c == 'W';
  }

  /** The named backreference \k&lt;name&gt;, or the identity escape 'k' when the name does not resolve. */
  private RegExpNode.Node parseNamedBackreference() {
    if (pos + 1 < pattern.length() && pattern.charAt(pos + 1) == '<') {
      int save = pos;
      pos += 2;
      int start = pos;
      while (!atEnd() && isNamePart(peek())) {
        pos++;
      }
      if (!atEnd() && peek() == '>') {
        String name = pattern.substring(start, pos);
        pos++;
        Integer number = groupByName.get(name);
        if (number == null) {
          number = namedGroups.get(name);
        }
        if (number != null) {
          return new RegExpNode.BackreferenceAtom(number, false);
        }
      }
      pos = save;
    }
    pos++;
    return new RegExpNode.CharacterAtom('k', false);
  }

  /** The class escape \d, \D, \s, \S, \w or \W as a node. */
  private RegExpNode.ClassAtom classEscape(char c) {
    RegExpNode.ClassAtom atom = new RegExpNode.ClassAtom(false, false);
    switch (c) {
      case 'd':
        atom.add('0', '9');
        break;
      case 'D':
        atom.negated = true;
        atom.add('0', '9');
        break;
      case 's':
        addWhitespace(atom);
        break;
      case 'S':
        atom.negated = true;
        addWhitespace(atom);
        break;
      case 'w':
        atom.add('0', '9');
        atom.add('A', 'Z');
        atom.add('_', '_');
        atom.add('a', 'z');
        break;
      case 'W':
        atom.negated = true;
        atom.add('0', '9');
        atom.add('A', 'Z');
        atom.add('_', '_');
        atom.add('a', 'z');
        break;
      default:
        break;
    }
    return atom;
  }

  private static void addWhitespace(RegExpNode.ClassAtom atom) {
    atom.add(0x09, 0x0D);
    atom.add(0x20, 0x20);
    atom.add(0xA0, 0xA0);
    atom.add(0x1680, 0x1680);
    atom.add(0x2000, 0x200A);
    atom.add(0x2028, 0x2029);
    atom.add(0x202F, 0x202F);
    atom.add(0x205F, 0x205F);
    atom.add(0x3000, 0x3000);
    atom.add(0xFEFF, 0xFEFF);
  }

  /**
   * Parses a character class with the Annex B tolerance V8 applies: an empty class, literal dashes in
   * the places a range cannot go, and a range whose end is not a single character that degrades to
   * its two members and a dash.
   */
  private RegExpNode.Node parseClass() {
    pos++;
    boolean negated = false;
    if (!atEnd() && peek() == '^') {
      negated = true;
      pos++;
    }
    RegExpNode.ClassAtom atom = new RegExpNode.ClassAtom(negated, false);
    boolean first = true;
    boolean closed = false;
    while (!atEnd()) {
      if (peek() == ']') {
        if (!first) {
          pos++;
          closed = true;
          break;
        }
        // An empty class: ']' right after '[' matches nothing.
        pos++;
        closed = true;
        break;
      }
      first = false;
      ClassMember member = parseClassMember();
      if (!atEnd() && peek() == '-' && pos + 1 < pattern.length()
          && pattern.charAt(pos + 1) != ']') {
        pos++;
        ClassMember upper = parseClassMember();
        if (member.single && upper.single) {
          if (member.value > upper.value) {
            throw error("Range out of order in character class");
          }
          atom.add(member.value, upper.value);
        } else {
          addMember(atom, member);
          atom.add('-', '-');
          if (upper.single || upper.classNode != null) {
            addMember(atom, upper);
          }
        }
        continue;
      }
      addMember(atom, member);
    }
    if (!closed) {
      throw error("Unterminated character class");
    }
    if (ignoreCase) {
      RegExpNode.ClassAtom expanded = new RegExpNode.ClassAtom(negated, false);
      for (int[] range : atom.ranges) {
        CaseFolding.addCaseEquivalents(expanded, range[0], range[1]);
      }
      expanded.negatedSets.addAll(atom.negatedSets);
      expanded.negated = negated;
      return expanded;
    }
    return atom;
  }

  /** Adds one class member: a single character or the ranges of a nested class escape. */
  private void addMember(RegExpNode.ClassAtom atom, ClassMember member) {
    if (member.classNode != null) {
      if (member.classNode.negated) {
        RegExpNode.ClassAtom base = new RegExpNode.ClassAtom(false, false);
        for (int[] range : member.classNode.ranges) {
          base.add(range[0], range[1]);
        }
        base.negated = true;
        atom.negatedSets.add(base);
      } else {
        for (int[] range : member.classNode.ranges) {
          atom.add(range[0], range[1]);
        }
      }
      return;
    }
    atom.add(member.value, member.value);
  }

  /** One member of a character class. */
  private static final class ClassMember {
    final char value;
    final boolean single;
    final RegExpNode.ClassAtom classNode;

    ClassMember(char value) {
      this.value = value;
      this.single = true;
      this.classNode = null;
    }

    ClassMember(RegExpNode.ClassAtom classNode) {
      this.value = 0;
      this.single = false;
      this.classNode = classNode;
    }
  }

  private ClassMember parseClassMember() {
    char c = peek();
    if (c != '\\') {
      pos++;
      return new ClassMember(c);
    }
    if (pos + 1 >= pattern.length()) {
      throw error("\\ at end of pattern");
    }
    char next = pattern.charAt(pos + 1);
    if (isClassEscape(next)) {
      pos += 2;
      return new ClassMember(classEscape(next));
    }
    if (next == 'b') {
      pos += 2;
      return new ClassMember('\b');
    }
    if (next == 'k') {
      pos += 2;
      return new ClassMember('k');
    }
    if (next == 'c') {
      pos += 2;
      if (!atEnd() && isWord(peek())) {
        char value = (char) (peek() % 32);
        pos++;
        return new ClassMember(value);
      }
      return new ClassMember('c');
    }
    pos++;
    if (next >= '0' && next <= '9') {
      return new ClassMember(parseDecimalEscape(true).value);
    }
    return new ClassMember(parseCharacterEscape());
  }

  /**
   * Parses a decimal escape: a backreference when the number names a group of this pattern, otherwise
   * the octal value of its leading octal digits, or the identity escape of a leading 8 or 9.
   */
  private Escaped parseDecimalEscape(boolean inClass) {
    int start = pos;
    int value = 0;
    int digits = 0;
    while (!atEnd() && peek() >= '0' && peek() <= '9' && digits < 3) {
      value = value * 10 + (peek() - '0');
      pos++;
      digits++;
    }
    if (totalGroups < 0) {
      totalGroups = countGroups();
    }
    if (!inClass && value > 0 && value <= totalGroups) {
      Escaped escaped = new Escaped();
      escaped.backreference = value;
      return escaped;
    }
    pos = start;
    return parseOctalEscape();
  }

  /** The LegacyOctalEscapeSequence of Annex B, or the identity escape of an 8 or a 9. */
  private Escaped parseOctalEscape() {
    int start = pos;
    int value = 0;
    int digits = 0;
    while (!atEnd() && peek() >= '0' && peek() <= '7' && digits < 3) {
      value = value * 8 + (peek() - '0');
      pos++;
      digits++;
    }
    if (digits == 0) {
      pos = start;
      char c = peek();
      pos++;
      return new Escaped(c);
    }
    return new Escaped((char) value);
  }

  /** The result of a decimal escape: a backreference number or a character. */
  private static final class Escaped {
    char value;
    int backreference;

    Escaped() {}

    Escaped(char value) {
      this.value = value;
    }
  }

  /**
   * Parses one character escape after the backslash: control letters, the hex and unicode forms, the
   * shorthand controls, and the identity escapes V8 accepts.
   */
  private char parseCharacterEscape() {
    if (atEnd()) {
      throw error("\\ at end of pattern");
    }
    char c = peek();
    switch (c) {
      case 'f': pos++; return '\f';
      case 'n': pos++; return '\n';
      case 'r': pos++; return '\r';
      case 't': pos++; return '\t';
      case 'v': pos++; return '\u000B';
      case 'c': {
        if (pos + 1 < pattern.length()) {
          char control = pattern.charAt(pos + 1);
          if ((control >= 'a' && control <= 'z') || (control >= 'A' && control <= 'Z')) {
            pos += 2;
            return (char) (control % 32);
          }
          pos += 2;
        } else {
          pos++;
        }
        failedControl = true;
        return 'c';
      }
      case 'x': {
        if (pos + 2 < pattern.length() && isHex(pattern.charAt(pos + 1))
            && isHex(pattern.charAt(pos + 2))) {
          char value = (char) Integer.parseInt(pattern.substring(pos + 1, pos + 3), 16);
          pos += 3;
          return value;
        }
        pos++;
        return 'x';
      }
      case 'u': {
        if (pos + 4 < pattern.length() && isHex(pattern.charAt(pos + 1))
            && isHex(pattern.charAt(pos + 2)) && isHex(pattern.charAt(pos + 3))
            && isHex(pattern.charAt(pos + 4))) {
          char value = (char) Integer.parseInt(pattern.substring(pos + 1, pos + 5), 16);
          pos += 5;
          return value;
        }
        pos++;
        return 'u';
      }
      default:
        pos++;
        return c;
    }
  }

  private boolean isWord(char c) {
    return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_';
  }

  private boolean isHex(char c) {
    return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F');
  }

  /** Parses the quantifier of an atom, with the Annex B literal '{' when it is not a quantifier. */
  private RegExpNode.Term parseQuantifier(RegExpNode.Node atom, int before) {
    if (atEnd() || !isQuantifierStart()) {
      return new RegExpNode.Term(atom, 1, 1, true, false, before + 1, groups);
    }
    char c = peek();
    int min;
    int max;
    if (c == '?') {
      pos++;
      min = 0;
      max = 1;
    } else if (c == '*') {
      pos++;
      min = 0;
      max = Integer.MAX_VALUE;
    } else if (c == '+') {
      pos++;
      min = 1;
      max = Integer.MAX_VALUE;
    } else {
      int[] bounds = parseBracesQuantifier();
      if (bounds[2] != 0) {
        throw error("numbers out of order in {} quantifier");
      }
      min = bounds[0];
      max = bounds[1];
    }
    boolean greedy = true;
    if (!atEnd() && peek() == '?') {
      pos++;
      greedy = false;
    }
    return new RegExpNode.Term(atom, min, max, greedy, false, before + 1, groups);
  }

  /** Parses {n}, {n,} and {n,m}; null when the braces are a literal sequence. */
  private int[] parseBracesQuantifier() {
    if (peek() != '{') {
      return null;
    }
    int save = pos;
    pos++;
    int min = 0;
    int digits = 0;
    while (!atEnd() && peek() >= '0' && peek() <= '9') {
      min = min * 10 + (peek() - '0');
      pos++;
      digits++;
    }
    if (digits == 0) {
      pos = save;
      return null;
    }
    int max = min;
    if (!atEnd() && peek() == ',') {
      pos++;
      max = 0;
      int maxDigits = 0;
      while (!atEnd() && peek() >= '0' && peek() <= '9') {
        max = max * 10 + (peek() - '0');
        pos++;
        maxDigits++;
      }
      if (maxDigits == 0) {
        max = Integer.MAX_VALUE;
      }
    }
    if (atEnd() || peek() != '}') {
      pos = save;
      return null;
    }
    pos++;
    return new int[] {min, max, min > max ? 1 : 0};
  }
}
