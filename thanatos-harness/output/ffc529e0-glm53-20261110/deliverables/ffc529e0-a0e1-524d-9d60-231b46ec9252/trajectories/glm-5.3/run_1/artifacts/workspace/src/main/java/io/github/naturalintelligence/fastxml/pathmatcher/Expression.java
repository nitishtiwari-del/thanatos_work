// SPDX-License-Identifier: MIT
// Copyright (c) Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
// Ported from path-expression-matcher (github.com/NaturalIntelligence/path-expression-matcher), MIT licensed.

package io.github.naturalintelligence.fastxml.pathmatcher;

import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsValue;

import java.util.ArrayList;
import java.util.List;

/**
 * A tag pattern expression, such as "root.users.user", "..user[id]:first" or
 * "root/users/user", parsed once into segments for fast matching.
 */
public final class Expression {

  /** One segment of a pattern: a tag with optional namespace, attribute and position. */
  static final class Segment {
    static final String TYPE_TAG = "tag";
    static final String TYPE_DEEP_WILDCARD = "deep-wildcard";

    String type = TYPE_TAG;
    String tag;
    String namespace;
    String attrName;
    String attrValue;
    String position;
    double positionValue;
  }

  private final JsValue pattern;
  private final String separator;
  private final List<Segment> segments;
  private final boolean deepWildcard;
  private final boolean attributeCondition;
  private final boolean positionSelector;

  /** Creates the expression the constructor Expression(pattern, options) creates. */
  public Expression(JsValue patternValue, JsValue options) {
    this.pattern = patternValue;
    JsValue separatorValue = options != null && options.isObject() && !options.isArray()
        ? options.asObject().get("separator") : JsValue.UNDEFINED;
    this.separator = separatorValue.isString() && !separatorValue.asString().isEmpty()
        ? separatorValue.asString() : ".";
    this.segments = parse(patternValue);
    boolean deep = false;
    boolean attribute = false;
    boolean position = false;
    for (Segment segment : segments) {
      deep |= Segment.TYPE_DEEP_WILDCARD.equals(segment.type);
      attribute |= segment.attrName != null;
      position |= segment.position != null;
    }
    this.deepWildcard = deep;
    this.attributeCondition = attribute;
    this.positionSelector = position;
  }

  /** Creates the expression with the default separator. */
  public Expression(JsValue patternValue) {
    this(patternValue, JsValue.UNDEFINED);
  }

  /** Creates the expression of a string pattern with the default separator. */
  public Expression(String pattern) {
    this(JsValue.of(pattern), JsValue.UNDEFINED);
  }

  /** Returns the pattern the expression was created from. */
  public JsValue pattern() {
    return pattern;
  }

  /** Returns the separator the expression splits its pattern with. */
  public String separator() {
    return separator;
  }

  /** Returns the parsed segments. */
  public List<Segment> segments() {
    return segments;
  }

  /** Returns the number of segments. */
  public int length() {
    return segments.size();
  }

  /** Returns true when the pattern contains a deep wildcard. */
  public boolean hasDeepWildcard() {
    return deepWildcard;
  }

  /** Returns true when a segment has an attribute condition. */
  public boolean hasAttributeCondition() {
    return attributeCondition;
  }

  /** Returns true when a segment has a position selector. */
  public boolean hasPositionSelector() {
    return positionSelector;
  }

  @Override
  public String toString() {
    return pattern.toDisplayString();
  }

  // ------------------------------------------------------------------
  // Parsing
  // ------------------------------------------------------------------

  /** Returns the length the value's length property holds, or NaN when it has none. */
  private static double lengthOf(JsValue value) {
    if (value.isString()) {
      return value.asString().length();
    }
    if (value.isArray()) {
      return value.asArray().size();
    }
    return Double.NaN;
  }

  /** Returns the unit at the position of a string, or the element of an array. */
  private static JsValue unitAt(JsValue value, int index) {
    if (value.isString()) {
      return JsValue.of(String.valueOf(value.asString().charAt(index)));
    }
    if (value.isArray()) {
      return value.asArray().at(index);
    }
    return JsValue.UNDEFINED;
  }

  /** Compares the unit with the separator as JavaScript's strict equality does. */
  private boolean isSeparator(JsValue unit) {
    return unit.isString() && unit.asString().equals(separator);
  }

  /** Splits the pattern into segments, treating two separators as a deep wildcard. */
  private List<Segment> parse(JsValue patternValue) {
    List<Segment> parsed = new ArrayList<>();
    if (patternValue.isUndefined() || patternValue.isNull()) {
      throw JsError.cannotRead(patternValue, "length");
    }
    double length = lengthOf(patternValue);
    if (Double.isNaN(length)) {
      return parsed;
    }
    StringBuilder currentPart = new StringBuilder();
    int i = 0;
    while (i < length) {
      JsValue unit = unitAt(patternValue, i);
      if (isSeparator(unit)) {
        if (i + 1 < length && isSeparator(unitAt(patternValue, i + 1))) {
          if (currentPart.toString().trim().length() > 0) {
            parsed.add(parseSegment(currentPart.toString().trim()));
            currentPart.setLength(0);
          }
          Segment segment = new Segment();
          segment.type = Segment.TYPE_DEEP_WILDCARD;
          parsed.add(segment);
          i += 2;
          continue;
        }
        if (currentPart.toString().trim().length() > 0) {
          parsed.add(parseSegment(currentPart.toString().trim()));
        }
        currentPart.setLength(0);
        i++;
        continue;
      }
      currentPart.append(unit.toDisplayString());
      i++;
    }
    if (currentPart.toString().trim().length() > 0) {
      parsed.add(parseSegment(currentPart.toString().trim()));
    }
    return parsed;
  }

  /** Parses one segment: its tag, namespace, attribute condition and position. */
  private Segment parseSegment(String part) {
    Segment segment = new Segment();

    String bracketContent = null;
    String withoutBrackets = part;
    String[] bracketMatch = matchBrackets(part);
    if (bracketMatch != null) {
      withoutBrackets = bracketMatch[0] + bracketMatch[2];
      if (bracketMatch[1].length() > 2) {
        bracketContent = bracketMatch[1].substring(1, bracketMatch[1].length() - 1);
      }
    }

    String namespace = null;
    String tagAndPosition = withoutBrackets;
    int nsIndex = withoutBrackets.indexOf("::");
    if (nsIndex >= 0) {
      namespace = withoutBrackets.substring(0, nsIndex).trim();
      tagAndPosition = withoutBrackets.substring(nsIndex + 2).trim();
      if (namespace.isEmpty()) {
        throw JsError.error("Invalid namespace in pattern: " + part);
      }
    }

    String tag;
    String positionMatch = null;
    int colonIndex = tagAndPosition.lastIndexOf(':');
    if (colonIndex >= 0) {
      String tagPart = tagAndPosition.substring(0, colonIndex).trim();
      String posPart = tagAndPosition.substring(colonIndex + 1).trim();
      if (isPositionKeyword(posPart)) {
        tag = tagPart;
        positionMatch = posPart;
      } else {
        tag = tagAndPosition;
      }
    } else {
      tag = tagAndPosition;
    }
    if (tag == null || tag.isEmpty()) {
      throw JsError.error("Invalid segment pattern: " + part);
    }

    segment.tag = tag;
    if (namespace != null && !namespace.isEmpty()) {
      segment.namespace = namespace;
    }

    if (bracketContent != null) {
      int eqIndex = bracketContent.indexOf('=');
      if (eqIndex >= 0) {
        segment.attrName = bracketContent.substring(0, eqIndex).trim();
        segment.attrValue = bracketContent.substring(eqIndex + 1).trim();
      } else {
        segment.attrName = bracketContent.trim();
      }
    }

    if (positionMatch != null) {
      double nth = nthOf(positionMatch);
      if (!Double.isNaN(nth)) {
        segment.position = "nth";
        segment.positionValue = nth;
      } else {
        segment.position = positionMatch;
      }
    }
    return segment;
  }

  /**
   * Splits the part around its bracket group, as the original's bracket pattern does:
   * at least one character before the group, no closing bracket inside it, and no line
   * terminator after it.
   */
  private static String[] matchBrackets(String part) {
    int open = part.indexOf('[');
    if (open <= 0) {
      return null;
    }
    int close = part.indexOf(']', open);
    if (close < 0 || hasLineTerminator(part, close + 1)) {
      return null;
    }
    return new String[] {part.substring(0, open),
        part.substring(open, close + 1), part.substring(close + 1)};
  }

  /** Returns true when the text holds a line terminator from the position onwards. */
  private static boolean hasLineTerminator(String text, int from) {
    for (int i = from; i < text.length(); i++) {
      char unit = text.charAt(i);
      if (unit == '\n' || unit == '\r' || unit == '\u2028' || unit == '\u2029') {
        return true;
      }
    }
    return false;
  }

  /** Returns the number of an nth(N) position selector, or NaN when it is not one. */
  private static double nthOf(String position) {
    if (!position.startsWith("nth(") || !position.endsWith(")")) {
      return Double.NaN;
    }
    String digits = position.substring(4, position.length() - 1);
    if (digits.isEmpty()) {
      return Double.NaN;
    }
    for (int i = 0; i < digits.length(); i++) {
      if (digits.charAt(i) < '0' || digits.charAt(i) > '9') {
        return Double.NaN;
      }
    }
    return Double.parseDouble(digits);
  }

  /** Returns true when the text is one of the position keywords. */
  private static boolean isPositionKeyword(String text) {
    if ("first".equals(text) || "last".equals(text) || "odd".equals(text)
        || "even".equals(text)) {
      return true;
    }
    return !Double.isNaN(nthOf(text));
  }
}
