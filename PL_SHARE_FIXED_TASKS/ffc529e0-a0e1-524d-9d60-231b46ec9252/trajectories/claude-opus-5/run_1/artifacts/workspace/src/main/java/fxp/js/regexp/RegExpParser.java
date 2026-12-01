/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js.regexp;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * The parser of a regular expression pattern, following the ECMAScript grammar with the web
 * compatibility extensions of Annex B that apply without the {@code u} flag.
 *
 * <p>The messages of the syntax errors it reports are the ones V8 reports, since they reach the
 * command as the message of a {@code SyntaxError}.</p>
 */
final class RegExpParser {

  /** A pattern that is not valid; the message is the reason V8 gives. */
  static final class SyntaxException extends RuntimeException {

    private static final long serialVersionUID = 1L;

    SyntaxException(String reason) {
      super(reason, null, false, false);
    }
  }

  /** One quantifier of a term. */
  private record Quantifier(int min, int max, boolean greedy) {
  }

  /** Either one code unit or a whole class, the two shapes of a class atom. */
  private record ClassAtom(int codeUnit, CharClass characters) {
  }

  private final String source;
  private final boolean dotAll;
  private final int totalCaptures;
  private final boolean hasNamedCaptures;
  private final Map<String, Integer> groupNames = new LinkedHashMap<>();
  private final List<String> namedReferences = new ArrayList<>();
  private int index;
  private int captureCount;

  RegExpParser(String source, boolean dotAll) {
    this.source = source;
    this.dotAll = dotAll;
    this.totalCaptures = countCaptures(source);
    this.hasNamedCaptures = findNamedCaptures(source);
  }

  /** The compiled pattern together with what matching needs to know about its groups. */
  record Parsed(RegExpNode root, int captureCount, Map<String, Integer> groupNames) {
  }

  /**
   * Parses the whole pattern.
   *
   * @return the compiled pattern
   */
  Parsed parse() {
    RegExpNode root = parseDisjunction();
    if (index < source.length()) {
      throw new SyntaxException("Unmatched ')'");
    }
    for (String name : namedReferences) {
      if (!groupNames.containsKey(name)) {
        throw new SyntaxException("Invalid named capture referenced");
      }
    }
    return new Parsed(root, captureCount, groupNames);
  }

  private RegExpNode parseDisjunction() {
    List<RegExpNode> alternatives = new ArrayList<>();
    alternatives.add(parseAlternative());
    while (index < source.length() && source.charAt(index) == '|') {
      index++;
      alternatives.add(parseAlternative());
    }
    return alternatives.size() == 1 ? alternatives.get(0)
        : new RegExpNode.Alternation(alternatives);
  }

  private RegExpNode parseAlternative() {
    List<RegExpNode> terms = new ArrayList<>();
    while (index < source.length()) {
      char c = source.charAt(index);
      if (c == '|' || c == ')') {
        break;
      }
      terms.add(parseTerm());
    }
    if (terms.isEmpty()) {
      return new RegExpNode.Empty();
    }
    return terms.size() == 1 ? terms.get(0) : new RegExpNode.Sequence(terms);
  }

  private RegExpNode parseTerm() {
    char c = source.charAt(index);
    if (c == '^') {
      index++;
      return new RegExpNode.Anchor(true);
    }
    if (c == '$') {
      index++;
      return new RegExpNode.Anchor(false);
    }
    if (c == '\\' && (at(index + 1) == 'b' || at(index + 1) == 'B')) {
      boolean negated = at(index + 1) == 'B';
      index += 2;
      return new RegExpNode.Boundary(negated);
    }
    if (c == '(' && at(index + 1) == '?') {
      char third = at(index + 2);
      if (third == '=' || third == '!') {
        index += 3;
        int before = captureCount;
        RegExpNode body = parseDisjunction();
        expectGroupEnd();
        return quantify(new RegExpNode.Lookaround(body, third == '!', false), before);
      }
      if (third == '<' && (at(index + 3) == '=' || at(index + 3) == '!')) {
        boolean negated = at(index + 3) == '!';
        index += 4;
        RegExpNode body = parseDisjunction();
        expectGroupEnd();
        if (quantifierAhead()) {
          throw new SyntaxException("Invalid quantifier");
        }
        return new RegExpNode.Lookaround(body, negated, true);
      }
    }
    int before = captureCount;
    RegExpNode atom = parseAtom();
    return quantify(atom, before);
  }

  private RegExpNode quantify(RegExpNode atom, int capturesBefore) {
    Quantifier quantifier = parseQuantifier();
    if (quantifier == null) {
      return atom;
    }
    return new RegExpNode.Repeat(atom, quantifier.min(), quantifier.max(), quantifier.greedy(),
        capturesBefore + 1, captureCount + 1);
  }

  private boolean quantifierAhead() {
    if (index >= source.length()) {
      return false;
    }
    char c = source.charAt(index);
    if (c == '*' || c == '+' || c == '?') {
      return true;
    }
    if (c != '{') {
      return false;
    }
    int saved = index;
    boolean found = readBraceQuantifier() != null;
    index = saved;
    return found;
  }

  private Quantifier parseQuantifier() {
    if (index >= source.length()) {
      return null;
    }
    char c = source.charAt(index);
    int min;
    int max;
    if (c == '*') {
      index++;
      min = 0;
      max = Integer.MAX_VALUE;
    } else if (c == '+') {
      index++;
      min = 1;
      max = Integer.MAX_VALUE;
    } else if (c == '?') {
      index++;
      min = 0;
      max = 1;
    } else if (c == '{') {
      Quantifier brace = readBraceQuantifier();
      if (brace == null) {
        return null;
      }
      min = brace.min();
      max = brace.max();
    } else {
      return null;
    }
    boolean greedy = true;
    if (index < source.length() && source.charAt(index) == '?') {
      index++;
      greedy = false;
    }
    return new Quantifier(min, max, greedy);
  }

  /**
   * Reads a {@code {n}}, {@code {n,}} or {@code {n,m}} quantifier.
   *
   * @return the quantifier, or null when the braces are not a quantifier, leaving the position
   *     where it was
   */
  private Quantifier readBraceQuantifier() {
    int saved = index;
    index++;
    long min = readDecimalDigits();
    if (min < 0) {
      index = saved;
      return null;
    }
    long max = min;
    if (index < source.length() && source.charAt(index) == ',') {
      index++;
      if (index < source.length() && source.charAt(index) == '}') {
        max = Integer.MAX_VALUE;
      } else {
        max = readDecimalDigits();
        if (max < 0) {
          index = saved;
          return null;
        }
      }
    }
    if (index >= source.length() || source.charAt(index) != '}') {
      index = saved;
      return null;
    }
    index++;
    if (min > max) {
      throw new SyntaxException("numbers out of order in {} quantifier");
    }
    return new Quantifier(clamp(min), clamp(max), true);
  }

  private static int clamp(long value) {
    return value > Integer.MAX_VALUE ? Integer.MAX_VALUE : (int) value;
  }

  private long readDecimalDigits() {
    int start = index;
    long value = 0;
    while (index < source.length() && isDecimalDigit(source.charAt(index))) {
      if (value < Integer.MAX_VALUE) {
        value = value * 10 + (source.charAt(index) - '0');
      }
      index++;
    }
    return index == start ? -1 : value;
  }

  private RegExpNode parseAtom() {
    char c = source.charAt(index);
    switch (c) {
      case '.':
        index++;
        return new RegExpNode.Class(dotAll ? CharClass.any() : CharClass.dot());
      case '\\':
        index++;
        return parseAtomEscape();
      case '[':
        return parseCharacterClass();
      case '(':
        return parseGroup();
      case '*':
      case '+':
      case '?':
        throw new SyntaxException("Nothing to repeat");
      case '{':
        if (quantifierAhead()) {
          throw new SyntaxException("Nothing to repeat");
        }
        index++;
        return new RegExpNode.Literal('{');
      default:
        index++;
        return new RegExpNode.Literal(c);
    }
  }

  private RegExpNode parseGroup() {
    index++;
    if (index < source.length() && source.charAt(index) == '?') {
      char kind = at(index + 1);
      if (kind == ':') {
        index += 2;
        RegExpNode body = parseDisjunction();
        expectGroupEnd();
        return body;
      }
      if (kind == '<') {
        index += 2;
        String name = parseGroupName();
        if (groupNames.containsKey(name)) {
          throw new SyntaxException("Duplicate capture group name");
        }
        int number = ++captureCount;
        groupNames.put(name, number);
        RegExpNode body = parseDisjunction();
        expectGroupEnd();
        return new RegExpNode.Capture(number, body);
      }
      throw new SyntaxException("Invalid group");
    }
    int number = ++captureCount;
    RegExpNode body = parseDisjunction();
    expectGroupEnd();
    return new RegExpNode.Capture(number, body);
  }

  private void expectGroupEnd() {
    if (index >= source.length() || source.charAt(index) != ')') {
      throw new SyntaxException("Unterminated group");
    }
    index++;
  }

  private String parseGroupName() {
    StringBuilder name = new StringBuilder();
    while (true) {
      if (index >= source.length()) {
        throw new SyntaxException("Invalid capture group name");
      }
      char c = source.charAt(index);
      if (c == '>') {
        index++;
        break;
      }
      if (c == '\\' && at(index + 1) == 'u') {
        int value = readHex(index + 2, 4);
        if (value < 0) {
          throw new SyntaxException("Invalid capture group name");
        }
        name.append((char) value);
        index += 6;
        continue;
      }
      if (!isIdentifierPart(c, name.length() == 0)) {
        throw new SyntaxException("Invalid capture group name");
      }
      name.append(c);
      index++;
    }
    if (name.length() == 0) {
      throw new SyntaxException("Invalid capture group name");
    }
    if (!isIdentifierPart(name.charAt(0), true)) {
      throw new SyntaxException("Invalid capture group name");
    }
    return name.toString();
  }

  private static boolean isIdentifierPart(char c, boolean first) {
    if (c == '$' || c == '_') {
      return true;
    }
    if (first) {
      return Character.isUnicodeIdentifierStart(c);
    }
    return Character.isUnicodeIdentifierPart(c) || c == 0x200c || c == 0x200d;
  }

  private RegExpNode parseAtomEscape() {
    if (index >= source.length()) {
      throw new SyntaxException("\\ at end of pattern");
    }
    char c = source.charAt(index);
    if (c >= '1' && c <= '9') {
      int saved = index;
      long number = readDecimalDigits();
      if (number <= totalCaptures && number <= Integer.MAX_VALUE) {
        return new RegExpNode.BackReference((int) number);
      }
      index = saved;
    }
    if (c == 'k' && hasNamedCaptures) {
      index++;
      if (index >= source.length() || source.charAt(index) != '<') {
        throw new SyntaxException("Invalid capture group name");
      }
      index++;
      String name = parseGroupName();
      namedReferences.add(name);
      return new NamedBackReference(name, groupNames);
    }
    CharClass cls = classEscape(c);
    if (cls != null) {
      index++;
      return new RegExpNode.Class(cls);
    }
    return new RegExpNode.Literal((char) characterEscape(false));
  }

  private CharClass classEscape(char c) {
    switch (c) {
      case 'd':
        return CharClass.digits();
      case 'D':
        return CharClass.complementOf(CharClass.digits());
      case 's':
        return CharClass.space();
      case 'S':
        return CharClass.complementOf(CharClass.space());
      case 'w':
        return CharClass.word();
      case 'W':
        return CharClass.complementOf(CharClass.word());
      default:
        return null;
    }
  }

  /**
   * Reads one character escape, the position being on the character after the backslash.
   *
   * @param inClass whether the escape is inside a character class, which Annex B treats slightly
   *     differently
   * @return the code unit the escape stands for
   */
  private int characterEscape(boolean inClass) {
    char c = source.charAt(index);
    switch (c) {
      case 'f':
        index++;
        return '\f';
      case 'n':
        index++;
        return '\n';
      case 'r':
        index++;
        return '\r';
      case 't':
        index++;
        return '\t';
      case 'v':
        index++;
        return 0x0b;
      case 'c': {
        char letter = at(index + 1);
        boolean control = (letter >= 'a' && letter <= 'z') || (letter >= 'A' && letter <= 'Z')
            || (inClass && (isDecimalDigit(letter) || letter == '_'));
        if (control) {
          index += 2;
          return letter % 32;
        }
        return '\\';
      }
      case 'x': {
        int value = readHex(index + 1, 2);
        if (value < 0) {
          index++;
          return 'x';
        }
        index += 3;
        return value;
      }
      case 'u': {
        int value = readHex(index + 1, 4);
        if (value < 0) {
          index++;
          return 'u';
        }
        index += 5;
        return value;
      }
      default:
        if (c >= '0' && c <= '7') {
          return readLegacyOctal();
        }
        index++;
        return c;
    }
  }

  private int readLegacyOctal() {
    int value = source.charAt(index) - '0';
    index++;
    int digits = 1;
    int limit = value <= 3 ? 3 : 2;
    while (digits < limit && index < source.length()) {
      char c = source.charAt(index);
      if (c < '0' || c > '7') {
        break;
      }
      value = value * 8 + (c - '0');
      index++;
      digits++;
    }
    return value;
  }

  private int readHex(int from, int count) {
    if (from + count > source.length()) {
      return -1;
    }
    int value = 0;
    for (int i = from; i < from + count; i++) {
      int digit = Character.digit(source.charAt(i), 16);
      if (digit < 0 || source.charAt(i) > 'f') {
        return -1;
      }
      value = value * 16 + digit;
    }
    return value;
  }

  private RegExpNode parseCharacterClass() {
    index++;
    CharClass cls = new CharClass();
    if (index < source.length() && source.charAt(index) == '^') {
      cls.negate();
      index++;
    }
    while (true) {
      if (index >= source.length()) {
        throw new SyntaxException("Unterminated character class");
      }
      if (source.charAt(index) == ']') {
        index++;
        return new RegExpNode.Class(cls);
      }
      ClassAtom first = parseClassAtom();
      if (first.characters() == null && index + 1 < source.length()
          && source.charAt(index) == '-' && source.charAt(index + 1) != ']') {
        index++;
        ClassAtom second = parseClassAtom();
        if (second.characters() == null) {
          if (first.codeUnit() > second.codeUnit()) {
            throw new SyntaxException("Range out of order in character class");
          }
          cls.addRange(first.codeUnit(), second.codeUnit());
        } else {
          cls.add((char) first.codeUnit());
          cls.add('-');
          cls.addClass(second.characters());
        }
        continue;
      }
      if (first.characters() == null) {
        cls.add((char) first.codeUnit());
      } else {
        cls.addClass(first.characters());
      }
    }
  }

  private ClassAtom parseClassAtom() {
    char c = source.charAt(index);
    if (c != '\\') {
      index++;
      return new ClassAtom(c, null);
    }
    index++;
    if (index >= source.length()) {
      throw new SyntaxException("\\ at end of pattern");
    }
    char escaped = source.charAt(index);
    CharClass cls = classEscape(escaped);
    if (cls != null) {
      index++;
      return new ClassAtom(0, cls);
    }
    if (escaped == 'b') {
      index++;
      return new ClassAtom(0x08, null);
    }
    if (escaped == '-') {
      index++;
      return new ClassAtom('-', null);
    }
    return new ClassAtom(characterEscape(true), null);
  }

  private char at(int position) {
    return position < source.length() ? source.charAt(position) : '\0';
  }

  private static boolean isDecimalDigit(char c) {
    return c >= '0' && c <= '9';
  }

  /**
   * Counts the capturing groups of a pattern, which backreferences need before parsing reaches
   * the groups themselves.
   *
   * @param source the pattern
   * @return the number of capturing groups
   */
  private static int countCaptures(String source) {
    int count = 0;
    boolean inClass = false;
    for (int i = 0; i < source.length(); i++) {
      char c = source.charAt(i);
      if (c == '\\') {
        i++;
      } else if (inClass) {
        if (c == ']') {
          inClass = false;
        }
      } else if (c == '[') {
        inClass = true;
      } else if (c == '(') {
        if (i + 1 >= source.length() || source.charAt(i + 1) != '?') {
          count++;
        } else if (i + 2 < source.length() && source.charAt(i + 2) == '<'
            && i + 3 < source.length() && source.charAt(i + 3) != '='
            && source.charAt(i + 3) != '!') {
          count++;
        }
      }
    }
    return count;
  }

  /**
   * Tells whether a pattern has a named capturing group, which decides how {@code \k} reads.
   *
   * @param source the pattern
   * @return true when the pattern has at least one named group
   */
  private static boolean findNamedCaptures(String source) {
    boolean inClass = false;
    for (int i = 0; i < source.length(); i++) {
      char c = source.charAt(i);
      if (c == '\\') {
        i++;
      } else if (inClass) {
        if (c == ']') {
          inClass = false;
        }
      } else if (c == '[') {
        inClass = true;
      } else if (c == '(' && i + 2 < source.length() && source.charAt(i + 1) == '?'
          && source.charAt(i + 2) == '<' && i + 3 < source.length()
          && source.charAt(i + 3) != '=' && source.charAt(i + 3) != '!') {
        return true;
      }
    }
    return false;
  }

  /** A backreference written with a group name, resolved once the whole pattern is parsed. */
  private static final class NamedBackReference extends RegExpNode {

    private final String name;
    private final Map<String, Integer> groupNames;

    NamedBackReference(String name, Map<String, Integer> groupNames) {
      this.name = name;
      this.groupNames = groupNames;
    }

    @Override
    int match(RegExpState state, int position, int direction, Continuation next) {
      Integer number = groupNames.get(name);
      if (number == null) {
        return next.run(position);
      }
      return new RegExpNode.BackReference(number).match(state, position, direction, next);
    }
  }
}
