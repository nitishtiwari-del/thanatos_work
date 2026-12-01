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
import java.util.ArrayList;
import java.util.HashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;

/**
 * An indexed collection of expressions, for matching many of them against one path.
 *
 * <p>Expressions are bucketed when they are added: by depth and terminal tag, by depth alone for
 * a wildcard tag, and by terminal tag for the ones holding a deep wildcard. Matching looks only
 * at the buckets that can match.</p>
 */
public final class ExpressionSet {

  /** Creates an empty set. */
  public ExpressionSet() {
  }

  private final Map<String, List<Expression>> byDepthAndTag = new HashMap<>();
  private final Map<Integer, List<Expression>> wildcardByDepth = new HashMap<>();
  private final List<Expression> deepWildcards = new ArrayList<>();
  private final Map<Object, List<Expression>> deepByTerminalTag = new HashMap<>();
  private final Set<Object> patterns = new LinkedHashSet<>();
  private boolean sealed;

  /**
   * Adds an expression, ignoring one whose pattern is already in the set.
   *
   * @param expression the expression
   * @throws JSError a {@code TypeError} when the set is sealed
   */
  public void add(Expression expression) {
    if (sealed) {
      throw JSError.typeError(
          "ExpressionSet is sealed. Create a new ExpressionSet to add more expressions.");
    }
    Object pattern = expression.pattern();
    if (patterns.contains(pattern)) {
      return;
    }
    patterns.add(pattern);
    JSArray segments = expression.segments();
    if (expression.hasDeepWildcard()) {
      fxp.js.JSObject lastSeg = segments.length() == 0 ? null
          : (fxp.js.JSObject) segments.get(segments.length() - 1);
      if (lastSeg != null && !JS.strictEquals(lastSeg.get("type"), "deep-wildcard")
          && !JS.strictEquals(lastSeg.get("tag"), "*")) {
        deepByTerminalTag.computeIfAbsent(lastSeg.get("tag"), key -> new ArrayList<>())
            .add(expression);
      } else {
        deepWildcards.add(expression);
      }
      return;
    }
    int depth = expression.length();
    fxp.js.JSObject lastSeg = segments.length() == 0 ? null
        : (fxp.js.JSObject) segments.get(segments.length() - 1);
    Object tag = lastSeg == null ? null : lastSeg.get("tag");
    if (!JS.truthy(tag) || JS.strictEquals(tag, "*")) {
      wildcardByDepth.computeIfAbsent(depth, key -> new ArrayList<>()).add(expression);
    } else {
      byDepthAndTag.computeIfAbsent(depth + ":" + JS.toStr(tag), key -> new ArrayList<>())
          .add(expression);
    }
  }

  /**
   * The number of expressions in the set.
   *
   * @return the size
   */
  public int size() {
    return patterns.size();
  }

  /** Seals the set against further additions. */
  public void seal() {
    sealed = true;
  }

  /**
   * Tells whether the path of a matcher matches any expression of the set.
   *
   * @param matcher the matcher
   * @return true when one of them matches
   */
  public boolean matchesAny(Matcher matcher) {
    return findMatch(matcher) != null;
  }

  /**
   * Finds the first expression of the set that the path of a matcher matches.
   *
   * @param matcher the matcher
   * @return the expression, or null when none matches
   */
  public Expression findMatch(Matcher matcher) {
    int depth = matcher.getDepth();
    Object tag = matcher.getCurrentTag();
    List<Expression> exact = byDepthAndTag.get(depth + ":" + JS.toStr(tag));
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
