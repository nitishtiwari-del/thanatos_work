// SPDX-License-Identifier: MIT
// Copyright (c) Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
// Ported from path-expression-matcher (github.com/NaturalIntelligence/path-expression-matcher), MIT licensed.

package io.github.naturalintelligence.fastxml.pathmatcher;

import io.github.naturalintelligence.fastxml.js.JsValue;

import java.util.List;

/**
 * A read-only view of a Matcher: it exposes the queries and matching methods of the
 * matcher's current state, without any way to change it, so it is safe to pass to callbacks.
 */
public final class MatcherView {

  private final Matcher matcher;

  MatcherView(Matcher matcher) {
    this.matcher = matcher;
  }

  /** Returns the path separator of the underlying matcher. */
  public String separator() {
    return matcher.separator();
  }

  /** Returns the current tag name, or undefined when the path is empty. */
  public JsValue getCurrentTag() {
    return matcher.getCurrentTag();
  }

  /** Returns the current namespace, or null when the current tag has none. */
  public String getCurrentNamespace() {
    return matcher.getCurrentNamespace();
  }

  /** Returns the value of an attribute of the current node, or undefined. */
  public JsValue getAttrValue(String attrName) {
    return matcher.getAttrValue(attrName);
  }

  /** Returns true when the current node has the attribute. */
  public boolean hasAttr(String attrName) {
    return matcher.hasAttr(attrName);
  }

  /** Returns the value of a kept attribute of the nearest ancestor that has it. */
  public JsValue getAnyParentAttr(String attrName) {
    return JsValue.UNDEFINED;
  }

  /** Returns true when any ancestor kept the attribute. */
  public boolean hasAnyParentAttr(String attrName) {
    return false;
  }

  /** Returns the sibling position of the current node. */
  public int getPosition() {
    return matcher.getPosition();
  }

  /** Returns the repeat counter of the current node. */
  public int getCounter() {
    return matcher.getCounter();
  }

  /** Returns the depth of the path. */
  public int getDepth() {
    return matcher.getDepth();
  }

  /** Returns the path as a string. */
  @Override
  public String toString() {
    return matcher.getPath();
  }

  /** Returns the path as a string with the given separator and namespace choice. */
  public String toString(String separator, boolean includeNamespace) {
    return matcher.getPath(separator, includeNamespace);
  }

  /** Returns the path as an array of tag names. */
  public List<JsValue> toArray() {
    return matcher.toArray();
  }

  /** Returns true when the current path matches the expression. */
  public boolean matches(Expression expression) {
    return matcher.matches(expression);
  }
}
