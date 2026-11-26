/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js.regex;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Parses a pattern of the ECMAScript regular expression dialect without the {@code u} and {@code v}
 * flags, including the Annex B extensions the web depends on: legacy octal escapes, identity
 * escapes, quantifiable lookaheads and literal braces.
 */
public final class Parser {
  /** A pattern that is not a regular expression. */
  public static final class PatternError extends RuntimeException {
    private static final long serialVersionUID = 1L;

    public PatternError(String message) {
      super(message);
    }
  }

  private final String pattern;
  private int position;
  private int captureCount;
  private int totalCaptures;
  private final Map<String, Integer> groupNames = new LinkedHashMap<>();
  private boolean hasNamedGroups;
  private boolean duplicateName;

  private Parser(String pattern) {
    this.pattern = pattern;
  }

  /** The parsed pattern. */
  public static final class Parsed {
    public final Node root;
    public final int captureCount;
    public final Map<String, Integer> groupNames;

    Parsed(Node root, int captureCount, Map<String, Integer> groupNames) {
      this.root = root;
      this.captureCount = captureCount;
      this.groupNames = groupNames;
    }
  }

  public static Parsed parse(String pattern) {
    Parser parser = new Parser(pattern);
    parser.prescan();
    Node root = parser.parseDisjunction();
    if (parser.position < pattern.length()) {
      if (pattern.charAt(parser.position) == ')') throw new PatternError("Unmatched ')'");
      throw new PatternError("Unterminated group");
    }
    if (parser.duplicateName) throw new PatternError("Duplicate capture group name");
    return new Parsed(root, parser.captureCount, parser.groupNames);
  }

  /** Counts the capture groups and collects their names before parsing. */
  private void prescan() {
    boolean inClass = false;
    int total = 0;
    for (int i = 0; i < pattern.length(); i++) {
      char c = pattern.charAt(i);
      if (c == '\\') {
        i++;
        continue;
      }
      if (inClass) {
        if (c == ']') inClass = false;
        continue;
      }
      if (c == '[') {
        inClass = true;
        continue;
      }
      if (c != '(') continue;
      if (i + 1 < pattern.length() && pattern.charAt(i + 1) == '?') {
        if (i + 2 < pattern.length() && pattern.charAt(i + 2) == '<' && i + 3 < pattern.length()
            && pattern.charAt(i + 3) != '=' && pattern.charAt(i + 3) != '!') {
          int end = pattern.indexOf('>', i + 3);
          total++;
          hasNamedGroups = true;
          if (end > 0) {
            String name = pattern.substring(i + 3, end);
            if (groupNames.containsKey(name)) {
              duplicateName = true;
            } else {
              groupNames.put(name, total);
            }
          }
        }
      } else {
        total++;
      }
    }
    totalCaptures = total;
  }

  private boolean end() {
    return position >= pattern.length();
  }

  private char peek() {
    return pattern.charAt(position);
  }

  private char peek(int ahead) {
    int index = position + ahead;
    return index < pattern.length() ? pattern.charAt(index) : '\0';
  }

  private boolean eat(char c) {
    if (!end() && peek() == c) {
      position++;
      return true;
    }
    return false;
  }

  private Node parseDisjunction() {
    List<Node> options = new ArrayList<>();
    options.add(parseAlternative());
    while (!end() && peek() == '|') {
      position++;
      options.add(parseAlternative());
    }
    return options.size() == 1 ? options.get(0) : new Node.Alt(options.toArray(new Node[0]));
  }

  private Node parseAlternative() {
    List<Node> parts = new ArrayList<>();
    while (!end() && peek() != '|' && peek() != ')') {
      parts.add(parseTerm());
    }
    if (parts.isEmpty()) return new Node.Empty();
    return parts.size() == 1 ? parts.get(0) : new Node.Seq(parts.toArray(new Node[0]));
  }

  private Node parseTerm() {
    char c = peek();
    if (c == '^') {
      position++;
      refuseQuantifier();
      return new Node.Assertion(Node.Assertion.BEGIN);
    }
    if (c == '$') {
      position++;
      refuseQuantifier();
      return new Node.Assertion(Node.Assertion.END);
    }
    if (c == '\\' && (peek(1) == 'b' || peek(1) == 'B')) {
      boolean positive = peek(1) == 'b';
      position += 2;
      refuseQuantifier();
      return new Node.Assertion(
          positive ? Node.Assertion.WORD_BOUNDARY : Node.Assertion.NOT_WORD_BOUNDARY);
    }
    if (c == '(' && peek(1) == '?' && (peek(2) == '=' || peek(2) == '!')) {
      boolean negative = peek(2) == '!';
      position += 3;
      int firstInside = captureCount + 1;
      Node body = parseDisjunction();
      expectGroupEnd();
      // Annex B allows a quantifier on a lookahead.
      return quantify(new Node.Look(body, false, negative), firstInside, captureCount);
    }
    if (c == '(' && peek(1) == '?' && peek(2) == '<' && (peek(3) == '=' || peek(3) == '!')) {
      boolean negative = peek(3) == '!';
      position += 4;
      Node body = parseDisjunction();
      expectGroupEnd();
      if (!end() && isQuantifierStart()) throw new PatternError("Invalid quantifier");
      return new Node.Look(body, true, negative);
    }
    if (c == '*' || c == '+' || c == '?') throw new PatternError("Nothing to repeat");
    if (c == '{' && quantifierAt(position) != null) throw new PatternError("Nothing to repeat");

    int firstCapture = captureCount + 1;
    Node atom = parseAtom();
    return quantify(atom, firstCapture, captureCount);
  }

  private void refuseQuantifier() {
    if (end()) return;
    char c = peek();
    if (c == '*' || c == '+' || c == '?') throw new PatternError("Nothing to repeat");
    if (c == '{' && quantifierAt(position) != null) throw new PatternError("Nothing to repeat");
  }

  private boolean isQuantifierStart() {
    char c = peek();
    return c == '*' || c == '+' || c == '?' || (c == '{' && quantifierAt(position) != null);
  }

  private void expectGroupEnd() {
    if (!eat(')')) throw new PatternError("Unterminated group");
  }

  /** Wraps an atom in its quantifier, when one follows. */
  private Node quantify(Node atom, int firstCapture, int lastCapture) {
    if (end()) return atom;
    int min;
    int max;
    char c = peek();
    if (c == '*') {
      position++;
      min = 0;
      max = Integer.MAX_VALUE;
    } else if (c == '+') {
      position++;
      min = 1;
      max = Integer.MAX_VALUE;
    } else if (c == '?') {
      position++;
      min = 0;
      max = 1;
    } else if (c == '{') {
      int[] bounds = quantifierAt(position);
      if (bounds == null) return atom;
      position = bounds[2];
      min = bounds[0];
      max = bounds[1];
      if (max < min) throw new PatternError("numbers out of order in {} quantifier");
    } else {
      return atom;
    }
    boolean greedy = !eat('?');
    if (!end() && isQuantifierStart()) throw new PatternError("Nothing to repeat");
    return new Node.Repeat(atom, min, max, greedy, firstCapture, lastCapture);
  }

  /** The bounds and end position of a {@code {n,m}} quantifier, or null when it is not one. */
  private int[] quantifierAt(int start) {
    int i = start + 1;
    int min = 0;
    int digits = 0;
    while (i < pattern.length() && isDigit(pattern.charAt(i))) {
      min = clampedAdd(min, pattern.charAt(i) - '0');
      digits++;
      i++;
    }
    if (digits == 0) return null;
    int max = min;
    if (i < pattern.length() && pattern.charAt(i) == ',') {
      i++;
      int maxDigits = 0;
      int value = 0;
      while (i < pattern.length() && isDigit(pattern.charAt(i))) {
        value = clampedAdd(value, pattern.charAt(i) - '0');
        maxDigits++;
        i++;
      }
      max = maxDigits == 0 ? Integer.MAX_VALUE : value;
    }
    if (i >= pattern.length() || pattern.charAt(i) != '}') return null;
    return new int[] {min, max, i + 1};
  }

  private static int clampedAdd(int value, int digit) {
    long next = (long) value * 10 + digit;
    return next > Integer.MAX_VALUE ? Integer.MAX_VALUE : (int) next;
  }

  private static boolean isDigit(char c) {
    return c >= '0' && c <= '9';
  }

  private Node parseAtom() {
    char c = peek();
    switch (c) {
      case '.':
        position++;
        return new Node.AnyChar();
      case '(':
        return parseGroup();
      case '[':
        return parseCharacterClass();
      case '\\':
        return parseAtomEscape();
      case ')':
        throw new PatternError("Unmatched ')'");
      default:
        position++;
        return new Node.Char(c);
    }
  }

  private Node parseGroup() {
    position++;
    if (eat('?')) {
      if (eat(':')) {
        Node body = parseDisjunction();
        expectGroupEnd();
        return body;
      }
      if (peek(0) == '<') {
        position++;
        String name = parseGroupName();
        int index = ++captureCount;
        groupNames.put(name, index);
        Node body = parseDisjunction();
        expectGroupEnd();
        return new Node.Capture(index, body);
      }
      throw new PatternError("Invalid group");
    }
    int index = ++captureCount;
    Node body = parseDisjunction();
    expectGroupEnd();
    return new Node.Capture(index, body);
  }

  private String parseGroupName() {
    StringBuilder name = new StringBuilder();
    while (!end() && peek() != '>') {
      char c = peek();
      if (c == '\\' && peek(1) == 'u') {
        position += 2;
        name.append(readUnicodeEscape());
        continue;
      }
      name.append(c);
      position++;
    }
    if (!eat('>') || name.length() == 0) throw new PatternError("Invalid capture group name");
    if (!isValidGroupName(name.toString())) throw new PatternError("Invalid capture group name");
    return name.toString();
  }

  private static boolean isValidGroupName(String name) {
    char first = name.charAt(0);
    if (!(Character.isUnicodeIdentifierStart(first) || first == '$' || first == '_')) return false;
    for (int i = 1; i < name.length(); i++) {
      char c = name.charAt(i);
      if (!(Character.isUnicodeIdentifierPart(c) || c == '$' || c == 0x200c || c == 0x200d)) {
        return false;
      }
    }
    return true;
  }

  private char readUnicodeEscape() {
    if (position + 4 <= pattern.length()) {
      String hex = pattern.substring(position, position + 4);
      if (isHex(hex)) {
        position += 4;
        return (char) Integer.parseInt(hex, 16);
      }
    }
    throw new PatternError("Invalid capture group name");
  }

  private static boolean isHex(String text) {
    for (int i = 0; i < text.length(); i++) {
      if (Character.digit(text.charAt(i), 16) < 0) return false;
    }
    return true;
  }

  private Node parseAtomEscape() {
    position++;
    if (end()) throw new PatternError("\\ at end of pattern");
    char c = peek();
    if (c >= '1' && c <= '9') {
      int start = position;
      int value = 0;
      while (!end() && isDigit(peek())) {
        value = clampedAdd(value, peek() - '0');
        position++;
      }
      if (value <= totalCaptures) return new Node.BackRef(value);
      position = start;
      return legacyNumericEscape();
    }
    if (c == 'k' && hasNamedGroups) {
      position++;
      if (!eat('<')) throw new PatternError("Invalid named reference");
      StringBuilder name = new StringBuilder();
      while (!end() && peek() != '>') {
        name.append(peek());
        position++;
      }
      if (!eat('>')) throw new PatternError("Invalid named reference");
      Integer index = groupNames.get(name.toString());
      if (index == null) throw new PatternError("Invalid named capture referenced");
      return new Node.BackRef(index);
    }
    CharSet set = classEscapeSet(c);
    if (set != null) {
      position++;
      return new Node.Class(set);
    }
    if (c == 'c') {
      char letter = peek(1);
      if ((letter >= 'a' && letter <= 'z') || (letter >= 'A' && letter <= 'Z')) {
        position += 2;
        return new Node.Char((char) (letter % 32));
      }
      // Annex B: a lone \c matches a backslash.
      return new Node.Char('\\');
    }
    return new Node.Char(readCharacterEscape());
  }

  /** The sets of {@code \d}, {@code \D}, {@code \s}, {@code \S}, {@code \w} and {@code \W}. */
  private static CharSet classEscapeSet(char c) {
    switch (c) {
      case 'd':
        return new CharSet().addSet(CharSet.DIGIT);
      case 'D':
        return new CharSet().addSet(CharSet.DIGIT).negate();
      case 's':
        return new CharSet().addSet(CharSet.SPACE);
      case 'S':
        return new CharSet().addSet(CharSet.SPACE).negate();
      case 'w':
        return new CharSet().addSet(CharSet.WORD);
      case 'W':
        return new CharSet().addSet(CharSet.WORD).negate();
      default:
        return null;
    }
  }

  /** A {@code \0}-style escape or, in Annex B, a decimal escape with no group to refer to. */
  private Node legacyNumericEscape() {
    char c = peek();
    if (c == '8' || c == '9') {
      position++;
      return new Node.Char(c);
    }
    return new Node.Char(readOctalEscape());
  }

  private char readOctalEscape() {
    int value = 0;
    int digits = 0;
    int limit = peek() <= '3' ? 3 : 2;
    while (digits < limit && !end() && peek() >= '0' && peek() <= '7') {
      value = value * 8 + (peek() - '0');
      position++;
      digits++;
    }
    return (char) value;
  }

  private char readCharacterEscape() {
    char c = peek();
    switch (c) {
      case 'f':
        position++;
        return '\f';
      case 'n':
        position++;
        return '\n';
      case 'r':
        position++;
        return '\r';
      case 't':
        position++;
        return '\t';
      case 'v':
        position++;
        return 0x0b;
      case 'x': {
        if (position + 3 <= pattern.length()
            && isHex(pattern.substring(position + 1, position + 3))) {
          char value = (char) Integer.parseInt(pattern.substring(position + 1, position + 3), 16);
          position += 3;
          return value;
        }
        position++;
        return 'x';
      }
      case 'u': {
        if (position + 5 <= pattern.length()
            && isHex(pattern.substring(position + 1, position + 5))) {
          char value = (char) Integer.parseInt(pattern.substring(position + 1, position + 5), 16);
          position += 5;
          return value;
        }
        position++;
        return 'u';
      }
      case '0': {
        position++;
        if (!end() && peek() >= '0' && peek() <= '7') {
          position--;
          return readOctalEscape();
        }
        return '\0';
      }
      default:
        position++;
        return c;
    }
  }

  private Node parseCharacterClass() {
    position++;
    CharSet set = new CharSet();
    boolean negated = eat('^');
    while (true) {
      if (end()) throw new PatternError("Unterminated character class");
      if (peek() == ']') {
        position++;
        break;
      }
      ClassAtom first = parseClassAtom();
      if (!end() && peek() == '-' && position + 1 < pattern.length()
          && pattern.charAt(position + 1) != ']') {
        position++;
        ClassAtom second = parseClassAtom();
        if (first.set != null || second.set != null) {
          // Annex B: a range with a class escape on either side is a union with '-'.
          addAtom(set, first);
          set.addRange('-', '-');
          addAtom(set, second);
        } else {
          if (first.value > second.value) {
            throw new PatternError("Range out of order in character class");
          }
          set.addRange(first.value, second.value);
        }
        continue;
      }
      addAtom(set, first);
    }
    if (negated) set.negate();
    return new Node.Class(set);
  }

  private static void addAtom(CharSet set, ClassAtom atom) {
    if (atom.set != null) {
      set.addSet(atom.set);
    } else {
      set.addRange(atom.value, atom.value);
    }
  }

  /** One member of a character class: a code unit or a whole class escape. */
  private static final class ClassAtom {
    char value;
    CharSet set;
  }

  private ClassAtom parseClassAtom() {
    ClassAtom atom = new ClassAtom();
    char c = peek();
    if (c != '\\') {
      position++;
      atom.value = c;
      return atom;
    }
    position++;
    if (end()) throw new PatternError("\\ at end of pattern");
    char escape = peek();
    CharSet set = classEscapeSet(escape);
    if (set != null) {
      position++;
      atom.set = set;
      return atom;
    }
    if (escape == 'b') {
      position++;
      atom.value = '\b';
      return atom;
    }
    if (escape == '-') {
      position++;
      atom.value = '-';
      return atom;
    }
    if (escape == 'k' && hasNamedGroups) throw new PatternError("Invalid escape");
    if (escape == 'c') {
      char letter = peek(1);
      if ((letter >= 'a' && letter <= 'z') || (letter >= 'A' && letter <= 'Z')
          || isDigit(letter) || letter == '_') {
        position += 2;
        atom.value = (char) (letter % 32);
        return atom;
      }
      atom.value = '\\';
      return atom;
    }
    if (escape >= '1' && escape <= '9') {
      atom.value = readOctalEscapeOrDigit();
      return atom;
    }
    atom.value = readCharacterEscape();
    return atom;
  }

  private char readOctalEscapeOrDigit() {
    char c = peek();
    if (c == '8' || c == '9') {
      position++;
      return c;
    }
    return readOctalEscape();
  }
}
