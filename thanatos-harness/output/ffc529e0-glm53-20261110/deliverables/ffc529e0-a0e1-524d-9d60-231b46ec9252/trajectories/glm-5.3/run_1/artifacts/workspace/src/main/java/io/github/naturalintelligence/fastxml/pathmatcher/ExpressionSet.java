// SPDX-License-Identifier: MIT
// Copyright (c) Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
// Ported from path-expression-matcher (github.com/NaturalIntelligence/path-expression-matcher), MIT licensed.

package io.github.naturalintelligence.fastxml.pathmatcher;

import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsValue;

import java.util.ArrayList;
import java.util.HashSet;
import java.util.IdentityHashMap;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;

/**
 * An indexed collection of expressions for efficient bulk matching: expressions are
 * indexed by depth and terminal tag name, so that only the relevant bucket is matched
 * against the current path.
 */
public final class ExpressionSet {

  private final Map<String, List<Expression>> byDepthAndTag = new LinkedHashMap<>();
  private final Map<Integer, List<Expression>> wildcardByDepth = new LinkedHashMap<>();
  private final List<Expression> deepWildcards = new ArrayList<>();
  private final Map<String, List<Expression>> deepByTerminalTag = new LinkedHashMap<>();
  private final Set<String> patternKeys = new HashSet<>();
  private final Map<JsValue, Boolean> patternObjects = new IdentityHashMap<>();
  private boolean sealed;

  /** Returns the key the runtime's Set keeps a primitive pattern under. */
  private static String patternKey(JsValue pattern) {
    if (pattern.isUndefined()) {
      return "undefined";
    }
    if (pattern.isNull()) {
      return "null";
    }
    if (pattern.isString()) {
      return "string:" + pattern.asString();
    }
    if (pattern.isNumber()) {
      double number = pattern.asNumber();
      if (number == 0) {
        return "number:0";
      }
      return "number:" + number;
    }
    if (pattern.isBoolean()) {
      return "boolean:" + pattern.asBoolean();
    }
    return null;
  }

  /** Returns true when the set already holds the expression's pattern. */
  private boolean hasPattern(JsValue pattern) {
    String key = patternKey(pattern);
    return key != null ? patternKeys.contains(key) : patternObjects.containsKey(pattern);
  }

  /** Adds the expression's pattern to the set of patterns the set holds. */
  private void addPattern(JsValue pattern) {
    String key = patternKey(pattern);
    if (key != null) {
      patternKeys.add(key);
    } else {
      patternObjects.put(pattern, Boolean.TRUE);
    }
  }

  /** Adds the expression, ignoring duplicates and rejecting additions after sealing. */
  public void add(Expression expression) {
    if (sealed) {
      throw JsError.typeError(
          "ExpressionSet is sealed. Create a new ExpressionSet to add more expressions.");
    }
    if (hasPattern(expression.pattern())) {
      return;
    }
    addPattern(expression.pattern());
    List<Expression.Segment> segments = expression.segments();
    if (expression.hasDeepWildcard()) {
      Expression.Segment last = segments.get(segments.size() - 1);
      if (last != null && !Expression.Segment.TYPE_DEEP_WILDCARD.equals(last.type)
          && !"*".equals(last.tag)) {
        deepByTerminalTag.computeIfAbsent(last.tag, key -> new ArrayList<>()).add(expression);
      } else {
        deepWildcards.add(expression);
      }
      return;
    }
    int depth = expression.length();
    Expression.Segment last = segments.isEmpty() ? null : segments.get(segments.size() - 1);
    String tag = last == null ? null : last.tag;
    if (tag == null || "*".equals(tag)) {
      wildcardByDepth.computeIfAbsent(depth, key -> new ArrayList<>()).add(expression);
    } else {
      byDepthAndTag.computeIfAbsent(depth + ":" + tag, key -> new ArrayList<>()).add(expression);
    }
  }

  /** Returns true when the pattern of the expression is in the set. */
  public boolean has(Expression expression) {
    return hasPattern(expression.pattern());
  }

  /** Returns the number of distinct patterns in the set. */
  public int size() {
    return patternKeys.size() + patternObjects.size();
  }

  /** Seals the set against further additions. */
  public void seal() {
    sealed = true;
  }

  /** Returns true when the set has been sealed. */
  public boolean isSealed() {
    return sealed;
  }

  /** Returns true when any expression of the set matches the matcher's current path. */
  public boolean matchesAny(Matcher matcher) {
    return findMatch(matcher) != null;
  }

  /** Returns the first expression that matches the matcher's current path, or null. */
  public Expression findMatch(Matcher matcher) {
    int depth = matcher.getDepth();
    String tag = matcher.getCurrentTag().toDisplayString();
    List<Expression> exact = byDepthAndTag.get(depth + ":" + tag);
    if (exact != null) {
      for (Expression expression : exact) {
        if (matcher.matches(expression)) {
          return expression;
        }
      }
    }
    List<Expression> wildcard = wildcardByDepth.get(depth);
    if (wildcard != null) {
      for (Expression expression : wildcard) {
        if (matcher.matches(expression)) {
          return expression;
        }
      }
    }
    List<Expression> deep = deepByTerminalTag.get(tag);
    if (deep != null) {
      for (Expression expression : deep) {
        if (matcher.matches(expression)) {
          return expression;
        }
      }
    }
    for (Expression expression : deepWildcards) {
      if (matcher.matches(expression)) {
        return expression;
      }
    }
    return null;
  }
}
