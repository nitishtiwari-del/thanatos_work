/*
 * SPDX-License-Identifier: MIT
 *
 * Ported from the path-expression-matcher package
 * (https://www.npmjs.com/package/path-expression-matcher), a runtime dependency of
 * fast-xml-parser.
 */
package fxp.deps.pathexpr;

import fxp.js.JSObject;

/**
 * A read-only view over a matcher, which the parser hands to callbacks.
 *
 * <p>It holds a reference to the matcher, so it always reflects the current state, and it has
 * query methods only.</p>
 */
public final class MatcherView extends JSObject {

  private final Matcher matcher;

  /**
   * Creates the view of a matcher.
   *
   * @param matcher the matcher to read from
   */
  MatcherView(Matcher matcher) {
    this.matcher = matcher;
    put("_matcher", matcher);
  }

  /**
   * The name of the current tag.
   *
   * @return the tag name, or null when the path is empty
   */
  public Object getCurrentTag() {
    return matcher.getCurrentTag();
  }

  /**
   * The namespace of the current tag.
   *
   * @return the namespace, or null when there is none
   */
  public Object getCurrentNamespace() {
    return matcher.getCurrentNamespace();
  }

  /**
   * The value of an attribute of the current node.
   *
   * @param attrName the attribute name
   * @return the value, or null when there is none
   */
  public Object getAttrValue(Object attrName) {
    return matcher.getAttrValue(attrName);
  }

  /**
   * Tells whether the current node has an attribute.
   *
   * @param attrName the attribute name
   * @return true when it has one
   */
  public boolean hasAttr(Object attrName) {
    return matcher.hasAttr(attrName);
  }

  /**
   * The position of the current node among its siblings.
   *
   * @return the position, -1 when the path is empty
   */
  public Object getPosition() {
    return matcher.getPosition();
  }

  /**
   * How many same-named siblings come before the current node.
   *
   * @return the counter, -1 when the path is empty
   */
  public Object getCounter() {
    return matcher.getCounter();
  }

  /**
   * The depth of the current path.
   *
   * @return how many tags are on the path
   */
  public int getDepth() {
    return matcher.getDepth();
  }

  /**
   * Matches the current path against an expression.
   *
   * @param expression the expression
   * @return true when the path matches
   */
  public boolean matches(Expression expression) {
    return matcher.matches(expression);
  }

  /**
   * Matches the current path against any expression of a set.
   *
   * @param expressions the set
   * @return true when one of them matches
   */
  public boolean matchesAny(ExpressionSet expressions) {
    return expressions.matchesAny(matcher);
  }

  @Override
  public String constructorName() {
    return "MatcherView";
  }

  @Override
  public String toString() {
    return matcher.pathString();
  }
}
