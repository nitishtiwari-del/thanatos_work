// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.regex;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/**
 * A parser for JavaScript regular expressions: the pattern syntax of the runtime's
 * dialect without the unicode flag, with its Annex B extensions and syntax errors.
 */
public final class RegexParser {

  private final String pattern;
  private final boolean ignoreCase;
  private final boolean dotAll;
  private final boolean multiline;
  private final boolean unicode;
  private int position;
  private int groupCount;
  private final Map<String, Integer> groupNames = new HashMap<>();

  private RegexParser(String pattern, boolean ignoreCase, boolean multiline, boolean dotAll,
      boolean unicode) {
    this.pattern = pattern;
    this.ignoreCase = ignoreCase;
    this.dotAll = dotAll;
    this.multiline = multiline;
    this.unicode = unicode;
  }

  /** Parses the pattern into the root node, counting the capture groups it has. */
  public static Parsed parse(String pattern, boolean ignoreCase, boolean multiline, boolean dotAll,
      boolean unicode) {
    RegexParser parser = new RegexParser(pattern, ignoreCase, multiline, dotAll, unicode);
    RegexNodes.Node root = parser.parseDisjunction();
    if (parser.position < parser.pattern.length()) {
      if (parser.pattern.charAt(parser.position) == ')') {
        throw new RegexSyntaxException(pattern, "Unmatched ')'");
      }
      throw new RegexSyntaxException(pattern, "Unterminated group");
    }
    return new Parsed(root, parser.groupCount, parser.groupNames);
  }

  /** The parsed pattern: its node, its capture group count and its group names. */
  public static final class Parsed {
    public final RegexNodes.Node root;
    public final int groupCount;
    public final Map<String, Integer> groupNames;

    Parsed(RegexNodes.Node root, int groupCount, Map<String, Integer> groupNames) {
      this.root = root;
      this.groupCount = groupCount;
      this.groupNames = groupNames;
    }
  }

  // ------------------------------------------------------------------
  // Disjunction and alternatives
  // ------------------------------------------------------------------

  private RegexNodes.Node parseDisjunction() {
    List<RegexNodes.Node> alternatives = new ArrayList<>();
    alternatives.add(parseAlternative());
    while (position < pattern.length() && pattern.charAt(position) == '|') {
      position++;
      alternatives.add(parseAlternative());
    }
    if (alternatives.size() == 1) {
      return alternatives.get(0);
    }
    return new RegexNodes.Disjunction(alternatives);
  }

  private RegexNodes.Node parseAlternative() {
    List<RegexNodes.Node> children = new ArrayList<>();
    while (position < pattern.length()) {
      char c = pattern.charAt(position);
      if (c == '|' || c == ')') {
        break;
      }
      children.add(parseTerm());
    }
    if (children.isEmpty()) {
      return new RegexNodes.Concat(children);
    }
    if (children.size() == 1) {
      return children.get(0);
    }
    return new RegexNodes.Concat(children);
  }

  // ------------------------------------------------------------------
  // Terms
  // ------------------------------------------------------------------

  private RegexNodes.Node parseTerm() {
    if (position >= pattern.length()) {
      return new RegexNodes.Concat(new ArrayList<>());
    }
    RegexNodes.Node atom = parseAtom();
    return parseQuantifierFor(atom);
  }

  /** Applies the quantifier that follows the atom, if there is one. */
  private RegexNodes.Node parseQuantifierFor(RegexNodes.Node atom) {
    if (position >= pattern.length()) {
      return atom;
    }
    char c = pattern.charAt(position);
    int min;
    int max;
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
      int[] bounds = parseBracedQuantifier();
      if (bounds == null) {
        return atom;
      }
      min = bounds[0];
      max = bounds[1];
    } else {
      return atom;
    }
    boolean greedy = true;
    if (position < pattern.length() && pattern.charAt(position) == '?') {
      position++;
      greedy = false;
    }
    return new RegexNodes.RepeatNode(atom, min, max, greedy);
  }

  /**
   * Parses a braced quantifier, returning null when the brace is not a quantifier and
   * must be read as an ordinary character instead.
   */
  private int[] parseBracedQuantifier() {
    int save = position;
    position++;
    int min = readDecimalDigits();
    if (min < 0) {
      position = save;
      return null;
    }
    int max = min;
    if (position < pattern.length() && pattern.charAt(position) == ',') {
      position++;
      if (position < pattern.length() && pattern.charAt(position) == '}') {
        max = Integer.MAX_VALUE;
      } else {
        max = readDecimalDigits();
        if (max < 0) {
          position = save;
          return null;
        }
      }
    }
    if (position >= pattern.length() || pattern.charAt(position) != '}') {
      position = save;
      return null;
    }
    if (max < min) {
      throw new RegexSyntaxException(pattern, "numbers out of order in {} quantifier");
    }
    position++;
    return new int[] {min, max};
  }

  /** Reads the decimal digits of a quantifier bound, or returns -1 when there are none. */
  private int readDecimalDigits() {
    int start = position;
    int value = 0;
    while (position < pattern.length() && pattern.charAt(position) >= '0'
        && pattern.charAt(position) <= '9') {
      value = value * 10 + (pattern.charAt(position) - '0');
      position++;
    }
    return position == start ? -1 : value;
  }

  // ------------------------------------------------------------------
  // Atoms
  // ------------------------------------------------------------------

  private RegexNodes.Node parseAtom() {
    char c = pattern.charAt(position);
    switch (c) {
      case '^':
        position++;
        return new RegexNodes.StartNode(multiline);
      case '$':
        position++;
        return new RegexNodes.EndNode(multiline);
      case '.':
        position++;
        return new RegexNodes.DotNode(dotAll);
      case '(':
        return parseGroup();
      case '[':
        return parseClass();
      case '\\':
        return parseEscape();
      case '*': case '+': case '?':
        throw new RegexSyntaxException(pattern, "Nothing to repeat");
      case '{': {
        int save = position;
        int[] bounds = parseBracedQuantifier();
        position = save;
        if (bounds != null) {
          throw new RegexSyntaxException(pattern, "Nothing to repeat");
        }
        position++;
        return new RegexNodes.CharacterNode(c, ignoreCase);
      }
      default:
        position++;
        return new RegexNodes.CharacterNode(c, ignoreCase);
    }
  }

  /** Parses a group, its prefixes and its contents. */
  private RegexNodes.Node parseGroup() {
    int save = position;
    position++;
    if (position >= pattern.length()) {
      throw new RegexSyntaxException(pattern, "Unterminated group");
    }
    if (pattern.charAt(position) == '?' && position + 1 < pattern.length()) {
      char next = pattern.charAt(position + 1);
      switch (next) {
        case ':': {
          position += 2;
          RegexNodes.Node child = parseDisjunction();
          expect(')');
          return new RegexNodes.GroupNode(-1, null, child);
        }
        case '=': case '!': {
          boolean negated = next == '!';
          position += 2;
          RegexNodes.Node child = parseDisjunction();
          expect(')');
          return new RegexNodes.LookaheadNode(child, negated);
        }
        case '<': {
          if (position + 2 < pattern.length()
              && (pattern.charAt(position + 2) == '='
                  || pattern.charAt(position + 2) == '!')) {
            boolean negated = pattern.charAt(position + 2) == '!';
            position += 3;
            RegexNodes.Node child = parseDisjunction();
            expect(')');
            return new RegexNodes.LookbehindNode(child, negated);
          }
          position += 2;
          String name = readGroupName();
          groupCount++;
          int index = groupCount;
          if (groupNames.containsKey(name)) {
            throw new RegexSyntaxException(pattern, "Duplicate capture group name");
          }
          groupNames.put(name, index);
          RegexNodes.Node child = parseDisjunction();
          expect(')');
          return new RegexNodes.GroupNode(index, name, child);
        }
        default:
          position = save;
          throw new RegexSyntaxException(pattern, "Invalid group");
      }
    }
    groupCount++;
    int index = groupCount;
    RegexNodes.Node child = parseDisjunction();
    expect(')');
    return new RegexNodes.GroupNode(index, null, child);
  }

  /** Reads the capture group name between this position and the closing bracket. */
  private String readGroupName() {
    int end = pattern.indexOf('>', position);
    if (end < position) {
      throw new RegexSyntaxException(pattern, "Invalid capture group name");
    }
    String name = pattern.substring(position, end);
    if (name.isEmpty() || !isValidGroupName(name)) {
      throw new RegexSyntaxException(pattern, "Invalid capture group name");
    }
    position = end + 1;
    return name;
  }

  /** Returns true when the name is a valid capture group name. */
  private static boolean isValidGroupName(String name) {
    char first = name.charAt(0);
    if (!Character.isLetter(first) && first != '_' && first != '$') {
      return false;
    }
    for (int i = 1; i < name.length(); i++) {
      char c = name.charAt(i);
      if (!Character.isLetterOrDigit(c) && c != '_' && c != '$') {
        return false;
      }
    }
    return true;
  }

  /** Consumes the closing parenthesis of a group. */
  private void expect(char c) {
    if (position >= pattern.length() || pattern.charAt(position) != c) {
      throw new RegexSyntaxException(pattern, "Unterminated group");
    }
    position++;
  }

  /** Parses an escape sequence outside a character class. */
  private RegexNodes.Node parseEscape() {
    position++;
    if (position >= pattern.length()) {
      throw new RegexSyntaxException(pattern, "\\ at end of pattern");
    }
    char c = pattern.charAt(position);
    switch (c) {
      case 'b':
        position++;
        return new RegexNodes.BoundaryNode(false);
      case 'B':
        position++;
        return new RegexNodes.BoundaryNode(true);
      case 'd': case 'D': case 's': case 'S': case 'w': case 'W':
        position++;
        return classEscape(c);
      case 'p': case 'P':
        return parseUnicodeProperty();
      case 'k': {
        if (position + 1 < pattern.length() && pattern.charAt(position + 1) == '<') {
          int end = pattern.indexOf('>', position + 2);
          if (end > position + 1) {
            String name = pattern.substring(position + 2, end);
            Integer index = groupNames.get(name);
            if (index == null) {
              throw new RegexSyntaxException(pattern, "Invalid named back reference");
            }
            position = end + 1;
            return new RegexNodes.BackreferenceNode(index, ignoreCase);
          }
        }
        position++;
        return new RegexNodes.CharacterNode('k', ignoreCase);
      }
      case '1': case '2': case '3': case '4': case '5': case '6': case '7': {
        int reference = readBackreferenceNumber();
        if (reference > 0) {
          return new RegexNodes.BackreferenceNode(reference, ignoreCase);
        }
        return new RegexNodes.CharacterNode(parseLegacyOctal(), ignoreCase);
      }
      case '8': case '9':
        position++;
        return new RegexNodes.CharacterNode(c, ignoreCase);
      default:
        return parseCharacterEscape();
    }
  }

  /**
   * Reads the number of a back reference, returning it when a capture group of that
   * number has already been parsed, and zero otherwise.
   */
  private int readBackreferenceNumber() {
    int start = position;
    int value = 0;
    while (position < pattern.length() && pattern.charAt(position) >= '0'
        && pattern.charAt(position) <= '9' && value <= groupCount) {
      value = value * 10 + (pattern.charAt(position) - '0');
      position++;
    }
    if (value >= 1 && value <= groupCount) {
      return value;
    }
    position = start;
    return 0;
  }

  /** Parses a legacy octal escape sequence, as Annex B allows outside unicode mode. */
  private int parseLegacyOctal() {
    int value = 0;
    int digits = 0;
    while (digits < 3 && position < pattern.length()) {
      char c = pattern.charAt(position);
      if (c < '0' || c > '7') {
        break;
      }
      int next = value * 8 + (c - '0');
      if (next > 255) {
        break;
      }
      value = next;
      position++;
      digits++;
    }
    return value;
  }

  /** Parses a character escape after the backslash, as an ordinary character. */
  private RegexNodes.Node parseCharacterEscape() {
    char c = pattern.charAt(position);
    switch (c) {
      case 't': position++; return new RegexNodes.CharacterNode('\t', ignoreCase);
      case 'n': position++; return new RegexNodes.CharacterNode('\n', ignoreCase);
      case 'r': position++; return new RegexNodes.CharacterNode('\r', ignoreCase);
      case 'v': position++; return new RegexNodes.CharacterNode(0x0B, ignoreCase);
      case 'f': position++; return new RegexNodes.CharacterNode(0x0C, ignoreCase);
      case '0': {
        position++;
        if (position < pattern.length() && pattern.charAt(position) >= '0'
            && pattern.charAt(position) <= '9') {
          position--;
          return new RegexNodes.CharacterNode(parseLegacyOctal(), ignoreCase);
        }
        return new RegexNodes.CharacterNode(0, ignoreCase);
      }
      case 'c': {
        if (position + 1 < pattern.length()) {
          char letter = pattern.charAt(position + 1);
          if ((letter >= 'a' && letter <= 'z') || (letter >= 'A' && letter <= 'Z')) {
            position += 2;
            return new RegexNodes.CharacterNode(letter & 0x1F, ignoreCase);
          }
        }
        position++;
        return new RegexNodes.CharacterNode('c', ignoreCase);
      }
      case 'x': {
        position++;
        int value = readHex(2);
        if (value >= 0) {
          return new RegexNodes.CharacterNode(value, ignoreCase);
        }
        return new RegexNodes.CharacterNode('x', ignoreCase);
      }
      case 'u': {
        position++;
        int value = readUnicodeEscape();
        if (value >= 0) {
          return new RegexNodes.CharacterNode(value, ignoreCase);
        }
        return new RegexNodes.CharacterNode('u', ignoreCase);
      }
      default:
        position++;
        return new RegexNodes.CharacterNode(c, ignoreCase);
    }
  }

  /**
   * Parses a unicode property escape. Only the unicode mode supports these, so without
   * it the runtime reads the sequence as the literal letter.
   */
  private RegexNodes.Node parseUnicodeProperty() {
    position++;
    if (position < pattern.length() && pattern.charAt(position) == '{') {
      int end = pattern.indexOf('}', position);
      if (end > position) {
        position = end + 1;
      }
    }
    return new RegexNodes.CharacterNode('p', ignoreCase);
  }

  /** Reads exactly count hexadecimal digits, or returns -1 when there are fewer. */
  private int readHex(int count) {
    if (position + count > pattern.length()) {
      return -1;
    }
    int value = 0;
    for (int i = 0; i < count; i++) {
      int digit = Character.digit(pattern.charAt(position + i), 16);
      if (digit < 0) {
        return -1;
      }
      value = value * 16 + digit;
    }
    position += count;
    return value;
  }

  /** Reads the unicode escape, in hexadecimal braces when the unicode flag is set. */
  private int readUnicodeEscape() {
    if (unicode && position < pattern.length() && pattern.charAt(position) == '{') {
      int end = pattern.indexOf('}', position);
      if (end > position) {
        try {
          int value = Integer.parseInt(pattern.substring(position + 1, end), 16);
          if (value <= 0x10FFFF) {
            position = end + 1;
            return value;
          }
        } catch (NumberFormatException error) {
          return -1;
        }
      }
      return -1;
    }
    return readHex(4);
  }

  /** Returns the class node of one of the six class escapes. */
  private RegexNodes.Node classEscape(char c) {
    List<int[]> ranges = new ArrayList<>();
    boolean negated = false;
    switch (c) {
      case 'd': case 'D': addDigits(ranges); negated = c == 'D'; break;
      case 'w': case 'W': addWord(ranges); negated = c == 'W'; break;
      case 's': case 'S': addSpace(ranges); negated = c == 'S'; break;
      default:
        break;
    }
    return new RegexNodes.ClassNode(ranges, new ArrayList<>(), negated, ignoreCase);
  }

  // ------------------------------------------------------------------
  // Character classes
  // ------------------------------------------------------------------

  private RegexNodes.Node parseClass() {
    position++;
    boolean negated = false;
    if (position < pattern.length() && pattern.charAt(position) == '^') {
      negated = true;
      position++;
    }
    List<int[]> ranges = new ArrayList<>();
    List<RegexNodes.Node> classes = new ArrayList<>();
    boolean first = true;
    while (true) {
      if (position >= pattern.length()) {
        throw new RegexSyntaxException(pattern, "Unterminated character class");
      }
      char c = pattern.charAt(position);
      if (c == ']' && !first) {
        position++;
        break;
      }
      first = false;
      int low = readClassUnit(ranges, classes);
      if (low < 0) {
        continue;
      }
      if (position < pattern.length() && pattern.charAt(position) == '-'
          && position + 1 < pattern.length() && pattern.charAt(position + 1) != ']') {
        position++;
        List<int[]> highRanges = new ArrayList<>();
        List<RegexNodes.Node> highClasses = new ArrayList<>();
        int high = readClassUnit(highRanges, highClasses);
        if (high >= 0) {
          if (high < low) {
            throw new RegexSyntaxException(pattern, "Range out of order in character class");
          }
          ranges.add(new int[] {low, high});
          continue;
        }
        ranges.add(new int[] {low, low});
        ranges.add(new int[] {'-', '-'});
        ranges.addAll(highRanges);
        classes.addAll(highClasses);
        continue;
      }
      ranges.add(new int[] {low, low});
    }
    return new RegexNodes.ClassNode(ranges, classes, negated, ignoreCase);
  }

  /**
   * Reads one unit of a character class, adding class escapes to the lists, and returning
   * the code unit of an ordinary character or -1 when a class escape was read instead.
   */
  private int readClassUnit(List<int[]> ranges, List<RegexNodes.Node> classes) {
    char c = pattern.charAt(position);
    if (c != '\\') {
      position++;
      return c;
    }
    position++;
    if (position >= pattern.length()) {
      throw new RegexSyntaxException(pattern, "Unterminated character class");
    }
    char escape = pattern.charAt(position);
    switch (escape) {
      case 'd': case 'D': case 's': case 'S': case 'w': case 'W':
        position++;
        classes.add(classEscape(escape));
        return -1;
      case 'b':
        position++;
        return 0x08;
      case 'p': case 'P':
        position++;
        parseUnicodeProperty();
        return 'p';
      case 'k':
        position++;
        return 'k';
      case 'c': {
        if (position + 1 < pattern.length()) {
          char letter = pattern.charAt(position + 1);
          if ((letter >= 'a' && letter <= 'z') || (letter >= 'A' && letter <= 'Z')
              || (letter >= '0' && letter <= '9')) {
            position += 2;
            return letter & 0x1F;
          }
        }
        position++;
        return 'c';
      }
      case '0':
        position++;
        if (position < pattern.length() && pattern.charAt(position) >= '0'
            && pattern.charAt(position) <= '9') {
          position--;
          return parseLegacyOctal();
        }
        return 0;
      case '1': case '2': case '3': case '4': case '5': case '6': case '7': case '8':
      case '9':
        if (escape == '8' || escape == '9') {
          position++;
          return escape;
        }
        return parseLegacyOctal();
      case 'x':
        position++;
        return readHexOrChar('x');
      case 'u':
        position++;
        return readUnicodeEscapeOrChar();
      default:
        return parseClassCharacterEscape();
    }
  }

  /** Reads a hex escape inside a class, falling back to the literal character. */
  private int readHexOrChar(char fallback) {
    int value = readHex(2);
    return value >= 0 ? value : fallback;
  }

  /** Reads a unicode escape inside a class, falling back to the literal character. */
  private int readUnicodeEscapeOrChar() {
    int value = readUnicodeEscape();
    return value >= 0 ? value : 'u';
  }

  /** Parses the escape of a single class character after the backslash. */
  private int parseClassCharacterEscape() {
    char c = pattern.charAt(position);
    switch (c) {
      case 't': position++; return '\t';
      case 'n': position++; return '\n';
      case 'r': position++; return '\r';
      case 'v': position++; return 0x0B;
      case 'f': position++; return 0x0C;
      default:
        position++;
        return c;
    }
  }

  // ------------------------------------------------------------------
  // Class ranges
  // ------------------------------------------------------------------

  private static void addDigits(List<int[]> ranges) {
    ranges.add(new int[] {'0', '9'});
  }

  private static void addWord(List<int[]> ranges) {
    ranges.add(new int[] {'0', '9'});
    ranges.add(new int[] {'A', 'Z'});
    ranges.add(new int[] {'_', '_'});
    ranges.add(new int[] {'a', 'z'});
  }

  private static void addSpace(List<int[]> ranges) {
    ranges.add(new int[] {0x0009, 0x000D});
    ranges.add(new int[] {0x0020, 0x0020});
    ranges.add(new int[] {0x00A0, 0x00A0});
    ranges.add(new int[] {0x1680, 0x1680});
    ranges.add(new int[] {0x2000, 0x200A});
    ranges.add(new int[] {0x2028, 0x2029});
    ranges.add(new int[] {0x202F, 0x202F});
    ranges.add(new int[] {0x205F, 0x205F});
    ranges.add(new int[] {0x3000, 0x3000});
    ranges.add(new int[] {0xFEFF, 0xFEFF});
  }
}
