// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js.regexp;

import com.jquense.yup.js.JsError;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * The ECMAScript pattern parser, with the Annex B forms the runtime accepts without the u and v
 * flags, and the runtime's own syntax errors.
 *
 * <p>The runtime decides between a back reference and a legacy octal escape by the number of
 * capture groups in the whole pattern, so the pattern is scanned for its capture groups before it
 * is parsed.
 */
public final class RegexParser {
  /** A bound that stands for no upper limit on a quantifier. */
  public static final int NO_MAX = -1;

  private final String pattern;
  private final String flags;
  private final int totalCaptures;
  private int pos;
  private int groupCount;
  private final Map<String, Integer> namedGroups = new LinkedHashMap<>();
  private final List<String> referencedNames = new ArrayList<>();
  private boolean namedGroupsPresent;

  private final boolean hasNamedGroups;

  private RegexParser(String pattern, String flags) {
    this.pattern = pattern;
    this.flags = flags;
    this.totalCaptures = scanCaptures(pattern);
    this.hasNamedGroups = scanForNamedGroups(pattern);
  }

  /** A parsed pattern. */
  public record Parsed(RegexNode root, int groupCount, List<String> names) {}

  /** Compiles a pattern, throwing the runtime's SyntaxError when it is not a valid pattern. */
  public static Parsed parse(String pattern, String flags) {
    RegexParser parser = new RegexParser(pattern, flags == null ? "" : flags);
    RegexNode root = parser.parseDisjunction();
    if (!parser.atEnd()) {
      // The only character a disjunction stops at is a ')' at the top level.
      throw parser.error("Unmatched ')'");
    }
    // An unresolvable reference is only reported once the pattern parses.
    if (parser.namedGroupsPresent) {
      for (String name : parser.referencedNames) {
        if (!parser.namedGroups.containsKey(name)) {
          throw parser.error("Invalid named capture referenced");
        }
      }
    }
    root = parser.resolveNamedReferences(root);
    return new Parsed(root, parser.groupCount, new ArrayList<>(parser.namedGroups.keySet()));
  }

  /**
   * The number of capture groups in a pattern: an unescaped '(' that is not the start of a
   * non-capturing or lookaround group, counted outside character classes. A named group counts,
   * so a reference inside it can point at it.
   */
  static int scanCaptures(String pattern) {
    int count = 0;
    int index = 0;
    int length = pattern.length();
    while (index < length) {
      char c = pattern.charAt(index);
      if (c == '\\') {
        index += 2;
        continue;
      }
      if (c == '[') {
        index++;
        boolean closed = false;
        while (index < length) {
          char inClass = pattern.charAt(index);
          if (inClass == '\\') {
            index += 2;
            continue;
          }
          index++;
          if (inClass == ']') {
            closed = true;
            break;
          }
        }
        if (!closed) break;
        continue;
      }
      if (c == '(' && isOpeningCapture(pattern, index)) {
        count++;
      }
      index++;
    }
    return count;
  }

  /** Whether the '(' at a position opens a capture group, named or not. */
  private static boolean isOpeningCapture(String pattern, int index) {
    if (index + 1 >= pattern.length()) return true;
    char next = pattern.charAt(index + 1);
    if (next != '?') return true;
    // (?<name> is a capture, but (?<= and (?<! are look-behinds.
    if (index + 2 < pattern.length() && pattern.charAt(index + 2) == '<') {
      return index + 3 >= pattern.length()
          || (pattern.charAt(index + 3) != '=' && pattern.charAt(index + 3) != '!');
    }
    return false;
  }

  /** Whether the pattern names a capture group, which makes every \k reference a reference. */
  static boolean scanForNamedGroups(String pattern) {
    int index = 0;
    int length = pattern.length();
    while (index < length) {
      char c = pattern.charAt(index);
      if (c == '\\') {
        index += 2;
        continue;
      }
      if (c == '[') {
        index++;
        boolean closed = false;
        while (index < length) {
          char inClass = pattern.charAt(index);
          if (inClass == '\\') {
            index += 2;
            continue;
          }
          index++;
          if (inClass == ']') {
            closed = true;
            break;
          }
        }
        if (!closed) break;
        continue;
      }
      if (c == '('
          && index + 2 < length
          && pattern.charAt(index + 1) == '?'
          && pattern.charAt(index + 2) == '<'
          && index + 3 < length
          && pattern.charAt(index + 3) != '='
          && pattern.charAt(index + 3) != '!') {
        return true;
      }
      index++;
    }
    return false;
  }

  private JsError error(String message) {
    return JsError.syntaxError(
        "Invalid regular expression: /" + pattern + "/" + flags + ": " + message);
  }

  private boolean atEnd() {
    return pos >= pattern.length();
  }

  private char peek() {
    return pattern.charAt(pos);
  }

  private char peek(int ahead) {
    return pos + ahead < pattern.length() ? pattern.charAt(pos + ahead) : '\0';
  }

  // -------------------------------------------------------------------------------------------------------------------
  // Structure

  private RegexNode parseDisjunction() {
    List<RegexNode> branches = new ArrayList<>();
    branches.add(parseAlternative());
    while (!atEnd() && peek() == '|') {
      pos++;
      branches.add(parseAlternative());
    }
    return branches.size() == 1 ? branches.get(0) : new RegexNode.Alternation(branches);
  }

  private RegexNode parseAlternative() {
    List<RegexNode> nodes = new ArrayList<>();
    while (!atEnd() && peek() != '|' && peek() != ')') {
      nodes.add(parseTerm());
    }
    return nodes.isEmpty() ? new RegexNode.Empty() : asSequence(nodes);
  }

  private static RegexNode asSequence(List<RegexNode> nodes) {
    return nodes.size() == 1 ? nodes.get(0) : new RegexNode.Sequence(nodes);
  }

  private RegexNode parseTerm() {
    int capturesBeforeAtom = groupCount;
    RegexNode atom = parseAtom();
    Quantifier quantifier = parseQuantifier();
    if (quantifier == null) return atom;
    if (atom instanceof RegexNode.Assertion) {
      throw error("Nothing to repeat");
    }
    if (quantifier.max != NO_MAX && quantifier.max < quantifier.min) {
      throw error("numbers out of order in {} quantifier");
    }
    if (atom instanceof RegexNode.Look look && look.behind()) {
      throw error("Invalid quantifier");
    }
    int firstCapture = capturesBeforeAtom;
    int captureCount = groupCount - capturesBeforeAtom;
    return new RegexNode.Repeat(
        atom, quantifier.min, quantifier.max, quantifier.greedy(), firstCapture, captureCount);
  }

  private record Quantifier(int min, int max, boolean greedy) {}

  /** A quantifier at the current position, or null when none is there. */
  private Quantifier parseQuantifier() {
    int min;
    int max;
    if (atEnd()) return null;
    char c = peek();
    switch (c) {
      case '*':
        pos++;
        min = 0;
        max = NO_MAX;
        break;
      case '+':
        pos++;
        min = 1;
        max = NO_MAX;
        break;
      case '?':
        pos++;
        min = 0;
        max = 1;
        break;
      case '{':
        int start = pos;
        pos++;
        Integer first = digits();
        if (first == null) {
          pos = start;
          return null;
        }
        min = first;
        max = first;
        if (!atEnd() && peek() == ',') {
          pos++;
          if (!atEnd() && peek() == '}') {
            max = NO_MAX;
          } else {
            Integer second = digits();
            if (second == null) {
              pos = start;
              return null;
            }
            max = second;
          }
        }
        if (atEnd() || peek() != '}') {
          pos = start;
          return null;
        }
        pos++;
        break;
      default:
        return null;
    }
    boolean greedy = true;
    if (!atEnd() && peek() == '?') {
      pos++;
      greedy = false;
    }
    return new Quantifier(min, max, greedy);
  }

  private Integer digits() {
    if (atEnd() || peek() < '0' || peek() > '9') return null;
    long value = 0;
    while (!atEnd() && peek() >= '0' && peek() <= '9') {
      value = value * 10 + (peek() - '0');
      if (value > 0xFFFFL) value = 0x10000L;
      pos++;
    }
    return (int) value;
  }

  private RegexNode parseAtom() {
    char c = peek();
    switch (c) {
      case '.':
        pos++;
        return new RegexNode.AnyChar();
      case '^':
        pos++;
        return new RegexNode.Assertion(RegexNode.Kind.START);
      case '$':
        pos++;
        return new RegexNode.Assertion(RegexNode.Kind.END);
      case '(':
        return parseGroup();
      case '[':
        return parseClass();
      case '\\':
        return parseAtomEscape();
      case '*':
      case '+':
      case '?':
        throw error("Nothing to repeat");
      case '{':
        {
          // A quantifier with nothing to repeat; otherwise the brace is a literal.
          int start = pos;
          pos++;
          Integer first = digits();
          if (first != null) {
            boolean ends = !atEnd() && peek() == '}';
            if (!ends && !atEnd() && peek() == ',') {
              pos++;
              ends = !atEnd() && peek() == '}';
              if (!ends) {
                Integer second = digits();
                ends = second != null && !atEnd() && peek() == '}';
              }
            }
            if (ends) throw error("Nothing to repeat");
          }
          pos = start + 1; // the literal brace
          return new RegexNode.Literal('{');
        }
      default:
        pos++;
        return new RegexNode.Literal(c);
    }
  }

  private RegexNode parseGroup() {
    pos++; // '('
    boolean capture = true;
    boolean look = false;
    String name = null;
    boolean behind = false;
    boolean negative = false;
    if (!atEnd() && peek() == '?') {
      pos++;
      if (atEnd()) throw error("Invalid group");
      char kind = peek();
      if (kind == ':' || kind == '=' || kind == '!') {
        pos++;
        capture = false;
        look = kind != ':';
        negative = kind == '!';
      } else if (kind == '<') {
        pos++;
        if (atEnd()) throw error("Unterminated group");
        char next = peek();
        if (next == '=' || next == '!') {
          pos++;
          capture = false;
          look = true;
          behind = true;
          negative = next == '!';
        } else {
          GroupName parsed = parseGroupName();
          if (parsed.error() != null) throw error(parsed.error());
          name = parsed.name();
        }
      } else {
        throw error("Invalid group");
      }
    }
    int index = 0;
    if (capture) {
      // The group is counted when it opens, so a back reference inside it can point at it.
      groupCount++;
      index = groupCount;
    }
    RegexNode body = parseDisjunction();
    if (atEnd() || peek() != ')') {
      throw error("Unterminated group");
    }
    pos++;
    if (capture && name != null) {
      // The name is registered only once the group's body has parsed, which is the runtime's order.
      namedGroupsPresent = true;
      if (namedGroups.putIfAbsent(name, index) != null) {
        throw error("Duplicate capture group name");
      }
    }
    if (!capture) {
      if (look) return new RegexNode.Look(body, behind, negative);
      // A plain group stands between its body and any quantifier behind it: an assertion or a
      // look-around inside one can be repeated.
      return new RegexNode.Sequence(List.of(body));
    }
    return new RegexNode.Capture(index, name, body);
  }

  /** A parsed group name, with the error the runtime reports for one it cannot parse. */
  private record GroupName(String name, String error) {}

  /**
   * A capture group name: an identifier by the runtime's rules, with its unicode escapes read as
   * single code units, ending at the closing bracket. Each unit stands on its own, so a name made
   * of a surrogate pair or of an escape past the BMP is not an identifier.
   */
  private GroupName parseGroupName() {
    StringBuilder name = new StringBuilder();
    boolean any = false;
    while (true) {
      if (atEnd()) return new GroupName(name.toString(), "Invalid capture group name");
      char c = peek();
      if (c == '>') {
        pos++;
        return any
            ? new GroupName(name.toString(), null)
            : new GroupName(name.toString(), "Invalid capture group name");
      }
      int unit;
      if (c == '\\') {
        pos++;
        if (atEnd() || peek() != 'u') return new GroupName("", "Invalid capture group name");
        pos++;
        unit = parseUnicodeEscapeUnit();
        if (unit < 0) return new GroupName("", "Invalid Unicode escape");
      } else {
        unit = c;
        pos++;
      }
      boolean valid = any ? isNamePart(unit) : isNameStart(unit);
      if (!valid) return new GroupName("", "Invalid capture group name");
      name.append((char) unit);
      any = true;
    }
  }

  /**
   * The code unit of a unicode escape that has already lost its backslash and 'u'. The braced form
   * may name a code point past the BMP, which the name rules then reject; out of range is an error
   * in its own right.
   */
  private int parseUnicodeEscapeUnit() {
    if (atEnd()) return -1;
    if (peek() == '{') {
      pos++;
      int value = 0;
      int digits = 0;
      while (!atEnd() && peek() != '}') {
        int digit = Character.digit(peek(), 16);
        if (digit < 0) return -1;
        value = value * 16 + digit;
        if (value > 0x10FFFF) return -1;
        digits++;
        pos++;
      }
      if (atEnd() || digits == 0 || digits > 6) return -1;
      pos++; // the closing brace
      return value;
    }
    int value = 0;
    for (int i = 0; i < 4; i++) {
      if (atEnd()) return -1;
      int digit = Character.digit(peek(), 16);
      if (digit < 0) return -1;
      value = value * 16 + digit;
      pos++;
    }
    return value;
  }

  private int codePointAt(int index) {
    return pattern.codePointAt(index);
  }

  /** Whether a code unit can start a group name, by the runtime's identifier rules. */
  private static boolean isNameStart(int cp) {
    if (cp > 0xFFFF) return false;
    if (Character.isSurrogate((char) cp)) return false;
    if (cp == '$' || cp == '_') return true;
    switch (Character.getType(cp)) {
      case Character.UPPERCASE_LETTER:
      case Character.LOWERCASE_LETTER:
      case Character.TITLECASE_LETTER:
      case Character.MODIFIER_LETTER:
      case Character.OTHER_LETTER:
      case Character.LETTER_NUMBER:
        return !isPatternSyntax(cp) && !isPatternWhitespace(cp);
      default:
        return false;
    }
  }

  /** Whether a code unit can continue a group name, by the runtime's identifier rules. */
  private static boolean isNamePart(int cp) {
    if (cp > 0xFFFF) return false;
    if (Character.isSurrogate((char) cp)) return false;
    if (cp == '$' || cp == '_' || cp == 0x200C || cp == 0x200D) return true;
    switch (Character.getType(cp)) {
      case Character.UPPERCASE_LETTER:
      case Character.LOWERCASE_LETTER:
      case Character.TITLECASE_LETTER:
      case Character.MODIFIER_LETTER:
      case Character.OTHER_LETTER:
      case Character.LETTER_NUMBER:
      case Character.NON_SPACING_MARK:
      case Character.COMBINING_SPACING_MARK:
      case Character.DECIMAL_DIGIT_NUMBER:
      case Character.CONNECTOR_PUNCTUATION:
        return !isPatternSyntax(cp) && !isPatternWhitespace(cp);
      default:
        return false;
    }
  }

  private static boolean isPatternSyntax(int cp) {
    return cp == 0x1885 || cp == 0x1886 || cp == 0x2118 || cp == 0x212E
        || (cp >= 0x309B && cp <= 0x309C);
  }

  private static boolean isPatternWhitespace(int cp) {
    return cp == 0x20 || cp == 0x09 || cp == 0x0A || cp == 0x0B || cp == 0x0C || cp == 0x0D
        || cp == 0x85 || cp == 0x200E || cp == 0x200F || cp == 0x2028 || cp == 0x2029;
  }

  // -------------------------------------------------------------------------------------------------------------------
  // Escapes

  /** An escape outside a character class. */
  private RegexNode parseAtomEscape() {
    pos++; // the backslash
    if (atEnd()) throw error("\\ at end of pattern");
    char c = peek();
    switch (c) {
      case 'f':
        pos++;
        return new RegexNode.Literal('\f');
      case 'n':
        pos++;
        return new RegexNode.Literal('\n');
      case 'r':
        pos++;
        return new RegexNode.Literal('\r');
      case 't':
        pos++;
        return new RegexNode.Literal('\t');
      case 'v':
        pos++;
        return new RegexNode.Literal('\u000b');
      case 'b':
        pos++;
        return new RegexNode.Assertion(RegexNode.Kind.WORD_BOUNDARY);
      case 'B':
        pos++;
        return new RegexNode.Assertion(RegexNode.Kind.NOT_WORD_BOUNDARY);
      case 'd':
      case 'D':
      case 's':
      case 'S':
      case 'w':
      case 'W':
        pos++;
        return new RegexNode.CharClass(false, List.of(new RegexNode.Item.Builtin(c)));
      case 'k':
        {
          int start = pos;
          pos++;
          if (!hasNamedGroups) {
            // The runtime reads the escape as its own character; what follows is parsed as itself.
            return new RegexNode.Literal('k');
          }
          if (!atEnd() && peek() == '<') {
            pos++;
            String name = tryBackreferenceName();
            if (name != null) {
              referencedNames.add(name);
              return new RegexNode.NamedBackref(name);
            }
            throw error("Invalid capture group name");
          }
          throw error("Invalid named reference");
        }
      case '0':
      case '1':
      case '2':
      case '3':
      case '4':
      case '5':
      case '6':
      case '7':
      case '8':
      case '9':
        {
          int start = pos;
          int number = scanDigits();
          // A back reference starts with a digit other than zero, and names a group that exists.
          if (c != '0' && number <= totalCaptures) {
            return new RegexNode.Backref(number);
          }
          if (number == 0) {
            // \0, unless a decimal digit follows.
            if (pos + 1 > pattern.length() || !isDecimalDigit(peek(1))) {
              pos = start + 1;
              return new RegexNode.Literal('\0');
            }
          }
          pos = start;
          Integer octal = parseLegacyOctal();
          if (octal != null) {
            return new RegexNode.Literal((char) (int) octal);
          }
          pos = start + 1;
          return new RegexNode.Literal(c);
        }
      case 'c':
        {
          if (pos + 1 < pattern.length() && isLetter(peek(1))) {
            char control = peek(1);
            pos += 2;
            return new RegexNode.Literal((char) (control % 32));
          }
          // Outside a class the runtime cannot interpret the escape, and the atom it builds
          // matches nothing at all.
          pos++;
          return new RegexNode.Never();
        }
      case 'x':
        {
          pos++;
          Integer value = hexDigits(2);
          if (value == null) return new RegexNode.Literal('x');
          return new RegexNode.Literal((char) (int) value);
        }
      case 'u':
        {
          pos++;
          Integer value = hexDigits(4);
          if (value == null) return new RegexNode.Literal('u');
          return new RegexNode.Literal((char) (int) value);
        }
      default:
        pos++;
        return new RegexNode.Literal(c);
    }
  }

  /** The digits at the current position as a number, consumed. */
  private int scanDigits() {
    if (atEnd() || peek() < '0' || peek() > '9') return 0;
    long value = 0;
    while (!atEnd() && peek() >= '0' && peek() <= '9') {
      value = value * 10 + (peek() - '0');
      if (value > 0xFFFFL) value = 0x10000L;
      pos++;
    }
    return (int) value;
  }

  private static boolean isDecimalDigit(char c) {
    return c >= '0' && c <= '9';
  }

  /**
   * A group name inside a \k reference, or null when the characters are not a name. The name's own
   * errors are only errors in a pattern that names a group; without one the escape stands for its
   * own characters.
   */
  private String tryBackreferenceName() {
    int start = pos;
    GroupName parsed = parseGroupName();
    if (parsed.error() != null) {
      pos = start;
      if (hasNamedGroups) throw error(parsed.error());
      return null;
    }
    return parsed.name();
  }

  /** The legacy octal escape at the current position, or null when there is none. */
  private Integer parseLegacyOctal() {
    if (atEnd() || peek() < '0' || peek() > '7') return null;
    int first = peek() - '0';
    if (first == 0) {
      // \0, unless an octal digit follows.
      if (pos + 1 < pattern.length() && pattern.charAt(pos + 1) >= '0' && pattern.charAt(pos + 1) <= '7') {
        // Fall through to the multi-digit forms.
      } else {
        pos++;
        return 0;
      }
    }
    int digits = first >= 4 ? 2 : 3;
    int value = 0;
    int count = 0;
    while (!atEnd() && count < digits && peek() >= '0' && peek() <= '7') {
      value = value * 8 + (peek() - '0');
      pos++;
      count++;
    }
    return value;
  }

  private Integer hexDigits(int count) {
    if (pos + count > pattern.length()) return null;
    int value = 0;
    for (int i = 0; i < count; i++) {
      int digit = Character.digit(pattern.charAt(pos + i), 16);
      if (digit < 0) return null;
      value = value * 16 + digit;
    }
    pos += count;
    return value;
  }

  private static boolean isLetter(char c) {
    return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z');
  }

  // -------------------------------------------------------------------------------------------------------------------
  // Character classes

  private RegexNode parseClass() {
    pos++; // '['
    boolean negated = false;
    if (!atEnd() && peek() == '^') {
      negated = true;
      pos++;
    }
    List<RegexNode.Item> items = new ArrayList<>();
    for (; ; ) {
      if (atEnd()) throw error("Unterminated character class");
      if (peek() == ']') {
        pos++;
        break;
      }
      Object low = parseClassAtom();
      if (low instanceof RegexNode.Item item) {
        items.add(item);
        continue;
      }
      if (low instanceof ClassFallback fallback) {
        // The runtime gives up on the escape and keeps both characters, the second of which can
        // still bound a range.
        items.add(new RegexNode.Item.Range(fallback.first(), fallback.first()));
        low = fallback.second();
      }
      char lowChar = (Character) low;
      // A range, unless the '-' is the last character before the closing bracket.
      if (!atEnd() && peek() == '-' && pos + 1 < pattern.length() && pattern.charAt(pos + 1) != ']') {
        pos++; // '-'
        Object high = parseClassAtom();
        if (high instanceof RegexNode.Item) {
          // A class escape cannot bound a range; the characters stand for themselves.
          items.add(new RegexNode.Item.Range(lowChar, lowChar));
          items.add(new RegexNode.Item.Range('-', '-'));
          items.add((RegexNode.Item) high);
          continue;
        }
        if (high instanceof ClassFallback highFallback) {
          items.add(new RegexNode.Item.Range(lowChar, lowChar));
          items.add(new RegexNode.Item.Range('-', '-'));
          items.add(new RegexNode.Item.Range(highFallback.first(), highFallback.first()));
          items.add(new RegexNode.Item.Range(highFallback.second(), highFallback.second()));
          continue;
        }
        char highChar = (Character) high;
        if (lowChar > highChar) {
          throw error("Range out of order in character class");
        }
        items.add(new RegexNode.Item.Range(lowChar, highChar));
        continue;
      }
      items.add(new RegexNode.Item.Range(lowChar, lowChar));
    }
    return new RegexNode.CharClass(negated, items);
  }

  /** A class member: a character, or a built-in class as an {@link RegexNode.Item}. */
  private Object parseClassAtom() {
    char c = peek();
    if (c != '\\') {
      pos++;
      return c;
    }
    pos++;
    if (atEnd()) throw error("\\ at end of pattern");
    char escape = peek();
    switch (escape) {
      case 'b':
        pos++;
        return '\b';
      case 'f':
        pos++;
        return '\f';
      case 'n':
        pos++;
        return '\n';
      case 'r':
        pos++;
        return '\r';
      case 't':
        pos++;
        return '\t';
      case 'v':
        pos++;
        return '\u000b';
      case 'd':
      case 'D':
      case 's':
      case 'S':
      case 'w':
      case 'W':
        pos++;
        return new RegexNode.Item.Builtin(escape);
      case 'c':
        {
          if (pos + 1 < pattern.length() && isClassControlLetter(peek(1))) {
            char control = peek(1);
            pos += 2;
            return (char) (control % 32);
          }
          // The runtime gives up on the escape and keeps both characters.
          pos++;
          return new ClassFallback('\\', 'c');
        }
      case 'x':
        {
          pos++;
          Integer value = hexDigits(2);
          if (value == null) return 'x';
          return (char) (int) value;
        }
      case 'u':
        {
          pos++;
          Integer value = hexDigits(4);
          if (value == null) return 'u';
          return (char) (int) value;
        }
      case '0':
      case '1':
      case '2':
      case '3':
      case '4':
      case '5':
      case '6':
      case '7':
        {
          Integer octal = parseLegacyOctal();
          if (octal != null) return (char) (int) octal;
          pos++;
          return escape;
        }
      case 'k':
        // A \k reference cannot appear in a class; in a pattern that names a group the escape is
        // not allowed to stand for itself either.
        if (hasNamedGroups) throw error("Invalid escape");
        pos++;
        return 'k';
      default:
        pos++;
        return escape;
    }
  }

  /** Two characters the runtime emits when a class escape fails to parse. */
  record ClassFallback(char first, char second) {}

  /** Replaces every named reference with the group it names. */
  private RegexNode resolveNamedReferences(RegexNode node) {
    if (node == null) return null;
    if (node instanceof RegexNode.NamedBackref ref) {
      Integer index = namedGroups.get(ref.name());
      if (index == null) throw error("Invalid named capture referenced");
      return new RegexNode.Backref(index);
    }
    if (node instanceof RegexNode.Alternation alt) {
      List<RegexNode> branches = new ArrayList<>();
      for (RegexNode branch : alt.branches()) branches.add(resolveNamedReferences(branch));
      return new RegexNode.Alternation(branches);
    }
    if (node instanceof RegexNode.Sequence seq) {
      List<RegexNode> nodes = new ArrayList<>();
      for (RegexNode child : seq.nodes()) nodes.add(resolveNamedReferences(child));
      return nodes.size() == 1 ? nodes.get(0) : new RegexNode.Sequence(nodes);
    }
    if (node instanceof RegexNode.Repeat repeat) {
      return new RegexNode.Repeat(
          resolveNamedReferences(repeat.child()),
          repeat.min(),
          repeat.max(),
          repeat.greedy(),
          repeat.firstCapture(),
          repeat.captureCount());
    }
    if (node instanceof RegexNode.Capture capture) {
      return new RegexNode.Capture(
          capture.index(), capture.name(), resolveNamedReferences(capture.child()));
    }
    if (node instanceof RegexNode.Look look) {
      return new RegexNode.Look(resolveNamedReferences(look.child()), look.behind(), look.negative());
    }
    return node;
  }

  /** The characters that can follow \c inside a class: the runtime's own word characters. */
  private static boolean isClassControlLetter(char c) {
    return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_';
  }
}
