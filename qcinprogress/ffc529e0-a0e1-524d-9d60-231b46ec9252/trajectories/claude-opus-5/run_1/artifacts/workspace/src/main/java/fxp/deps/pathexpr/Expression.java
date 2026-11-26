/*
 * SPDX-License-Identifier: MIT
 *
 * Ported from the path-expression-matcher package
 * (https://www.npmjs.com/package/path-expression-matcher), a runtime dependency of
 * fast-xml-parser.
 */
package fxp.deps.pathexpr;

import fxp.js.JS;
import fxp.js.JSArray;
import fxp.js.JSError;
import fxp.js.JSObject;
import fxp.js.JSString;
import fxp.js.regexp.MatchResult;
import fxp.js.regexp.RegExpPattern;

/**
 * A parsed tag pattern, such as {@code root.users.user}, {@code ..user[id]} or
 * {@code ns::user:first}.
 *
 * <p>The pattern is split on the separator, where two separators in a row stand for a deep
 * wildcard; each part becomes a segment holding a tag, and optionally a namespace, an attribute
 * condition and a position selector.</p>
 *
 * <p>The object keeps its members as properties, in the order the package assigns them, because a
 * callback may hand it to {@code JSON.stringify}.</p>
 */
public final class Expression extends JSObject {

  private static final RegExpPattern BRACKETS =
      RegExpPattern.compile("^([^\\[]+)(\\[[^\\]]*\\])(.*)$", "");
  private static final RegExpPattern NTH = RegExpPattern.compile("^nth\\((\\d+)\\)$", "");

  /**
   * Parses a pattern.
   *
   * @param pattern the pattern, normally a string
   * @param separator the separator the pattern uses, {@code null} for the default {@code .}
   */
  public Expression(Object pattern, Object separator) {
    put("pattern", pattern);
    put("separator", JS.truthy(separator) ? separator : ".");
    JSArray segments = parse(pattern);
    put("segments", segments);
    put("data", null);
    boolean deepWildcard = false;
    boolean attributeCondition = false;
    boolean positionSelector = false;
    for (Object item : segments.items()) {
      JSObject segment = (JSObject) item;
      deepWildcard |= JS.strictEquals(segment.get("type"), "deep-wildcard");
      attributeCondition |= segment.get("attrName") != null;
      positionSelector |= segment.get("position") != null;
    }
    put("_hasDeepWildcard", deepWildcard);
    put("_hasAttributeCondition", attributeCondition);
    put("_hasPositionSelector", positionSelector);
  }

  /**
   * The segments of the pattern.
   *
   * @return the segments, each a plain object
   */
  public JSArray segments() {
    return (JSArray) get("segments");
  }

  /**
   * The pattern as it was given.
   *
   * @return the pattern value
   */
  public Object pattern() {
    return get("pattern");
  }

  /**
   * Whether the pattern holds a deep wildcard.
   *
   * @return true when it does
   */
  public boolean hasDeepWildcard() {
    return JS.truthy(get("_hasDeepWildcard"));
  }

  /**
   * The number of segments, which the {@code length} getter reports.
   *
   * @return the segment count
   */
  public int length() {
    return segments().length();
  }

  private JSArray parse(Object pattern) {
    JSArray segments = new JSArray();
    Object separator = get("separator");
    Object lengthValue = JS.getProperty(pattern, "length");
    String currentPart = "";
    int i = 0;
    while (JS.lessThan((double) i, lengthValue)) {
      Object unit = JS.getProperty(pattern, Integer.toString(i));
      if (JS.strictEquals(unit, separator)) {
        boolean deep = JS.lessThan((double) (i + 1), lengthValue)
            && JS.strictEquals(JS.getProperty(pattern, Integer.toString(i + 1)), separator);
        if (deep) {
          if (JS.truthy(JSString.trim(currentPart))) {
            segments.push(parseSegment(JSString.trim(currentPart)));
            currentPart = "";
          }
          JSObject wildcard = new JSObject();
          wildcard.put("type", "deep-wildcard");
          segments.push(wildcard);
          i += 2;
        } else {
          if (JS.truthy(JSString.trim(currentPart))) {
            segments.push(parseSegment(JSString.trim(currentPart)));
          }
          currentPart = "";
          i++;
        }
      } else {
        currentPart = JS.concat(currentPart, unit);
        i++;
      }
    }
    if (JS.truthy(JSString.trim(currentPart))) {
      segments.push(parseSegment(JSString.trim(currentPart)));
    }
    return segments;
  }

  /**
   * Parses one part of a pattern into a segment.
   *
   * @param part the part, already trimmed
   * @return the segment
   */
  private JSObject parseSegment(String part) {
    JSObject segment = new JSObject();
    segment.put("type", "tag");
    String bracketContent = null;
    String withoutBrackets = part;
    MatchResult brackets = BRACKETS.firstMatch(part, 0);
    if (brackets != null) {
      withoutBrackets = brackets.group(1) + brackets.group(3);
      if (JS.truthy(brackets.group(2))) {
        String content = JSString.slice(brackets.group(2), 1, -1);
        if (JS.truthy(content)) {
          bracketContent = content;
        }
      }
    }
    String namespace = null;
    String tagAndPosition = withoutBrackets;
    if (withoutBrackets.contains("::")) {
      int nsIndex = withoutBrackets.indexOf("::");
      namespace = JSString.trim(withoutBrackets.substring(0, nsIndex));
      tagAndPosition = JSString.trim(withoutBrackets.substring(nsIndex + 2));
      if (!JS.truthy(namespace)) {
        throw JSError.error("Invalid namespace in pattern: " + part);
      }
    }
    String tag;
    String positionMatch = null;
    if (tagAndPosition.indexOf(':') >= 0) {
      int colonIndex = tagAndPosition.lastIndexOf(':');
      String tagPart = JSString.trim(tagAndPosition.substring(0, colonIndex));
      String posPart = JSString.trim(tagAndPosition.substring(colonIndex + 1));
      boolean keyword = posPart.equals("first") || posPart.equals("last")
          || posPart.equals("odd") || posPart.equals("even") || NTH.test(posPart);
      if (keyword) {
        tag = tagPart;
        positionMatch = posPart;
      } else {
        tag = tagAndPosition;
      }
    } else {
      tag = tagAndPosition;
    }
    if (!JS.truthy(tag)) {
      throw JSError.error("Invalid segment pattern: " + part);
    }
    segment.put("tag", tag);
    if (JS.truthy(namespace)) {
      segment.put("namespace", namespace);
    }
    if (bracketContent != null) {
      if (bracketContent.indexOf('=') >= 0) {
        int equals = bracketContent.indexOf('=');
        segment.put("attrName", JSString.trim(bracketContent.substring(0, equals)));
        segment.put("attrValue", JSString.trim(bracketContent.substring(equals + 1)));
      } else {
        segment.put("attrName", JSString.trim(bracketContent));
      }
    }
    if (positionMatch != null) {
      MatchResult nth = NTH.firstMatch(positionMatch, 0);
      if (nth != null) {
        segment.put("position", "nth");
        segment.put("positionValue", fxp.js.JSNumber.parseInt(nth.group(1), 10));
      } else {
        segment.put("position", positionMatch);
      }
    }
    return segment;
  }

  @Override
  public String constructorName() {
    return "Expression";
  }

  @Override
  public String toString() {
    return JS.toStr(get("pattern"));
  }
}
