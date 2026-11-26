// SPDX-License-Identifier: MIT
// Copyright (c) Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
// Ported from path-expression-matcher (github.com/NaturalIntelligence/path-expression-matcher), MIT licensed.

package io.github.naturalintelligence.fastxml.pathmatcher;

import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

/**
 * Tracks the current path in an XML or JSON tree and matches it against expressions: a stack
 * of nodes from the root to the current tag, with the attributes of the current tag only,
 * and with sibling tracking to work out each node's position and repeat counter.
 */
public final class Matcher {

  /** One node of the path: the tag, its attributes, its position and its counter. */
  private static final class Node {
    JsValue tag;
    JsObject values;
    int position;
    int counter;
    String namespace;
  }

  /** The sibling bookkeeping of one level: how often each tag was seen, and the total. */
  private static final class Level {
    final Map<String, Integer> counts = new HashMap<>();
    int total;
  }

  private final String separator;
  private final List<Node> path = new ArrayList<>();
  private final List<Level> siblingStacks = new ArrayList<>();
  private final MatcherView view;
  private String pathStringCache;

  /** Creates a matcher with the default separator. */
  public Matcher() {
    this(".");
  }

  /** Creates a matcher that joins paths with the given separator. */
  public Matcher(String separator) {
    this.separator = separator == null || separator.isEmpty() ? "." : separator;
    this.view = new MatcherView(this);
  }

  /** Returns the path separator. */
  public String separator() {
    return separator;
  }

  /** Returns the read-only view of this matcher, safe to pass to callbacks. */
  public MatcherView readOnly() {
    return view;
  }

  // ------------------------------------------------------------------
  // Path
  // ------------------------------------------------------------------

  /** Pushes a tag onto the path with optional attributes and namespace. */
  public void push(JsValue tagName, JsObject attrValues, String namespace) {
    pathStringCache = null;
    if (!path.isEmpty()) {
      path.get(path.size() - 1).values = null;
    }
    int currentLevel = path.size();
    while (siblingStacks.size() <= currentLevel) {
      siblingStacks.add(null);
    }
    Level level = siblingStacks.get(currentLevel);
    if (level == null) {
      level = new Level();
      siblingStacks.set(currentLevel, level);
    }
    String siblingKey = namespace != null && !namespace.isEmpty()
        ? namespace + ":" + tagName.toDisplayString() : tagName.toDisplayString();
    Integer seen = level.counts.get(siblingKey);
    int counter = seen == null ? 0 : seen;
    int position = level.total;
    level.counts.put(siblingKey, counter + 1);
    level.total++;

    Node node = new Node();
    node.tag = tagName;
    node.position = position;
    node.counter = counter;
    node.namespace = namespace;
    node.values = attrValues;
    path.add(node);
  }

  /** Pushes a tag onto the path with attributes and no namespace. */
  public void push(JsValue tagName, JsObject attrValues) {
    push(tagName, attrValues, null);
  }

  /** Pushes a tag onto the path without attributes. */
  public void push(JsValue tagName) {
    push(tagName, null, null);
  }

  /** Pops the last tag from the path. */
  public void pop() {
    if (path.isEmpty()) {
      return;
    }
    pathStringCache = null;
    path.remove(path.size() - 1);
    if (siblingStacks.size() > path.size() + 1) {
      while (siblingStacks.size() > path.size() + 1) {
        siblingStacks.remove(siblingStacks.size() - 1);
      }
    }
  }

  /** Updates the attributes of the current node. */
  public void updateCurrent(JsObject attrValues) {
    if (!path.isEmpty() && attrValues != null) {
      path.get(path.size() - 1).values = attrValues;
    }
  }

  /** Clears the path. */
  public void reset() {
    pathStringCache = null;
    path.clear();
    siblingStacks.clear();
  }

  // ------------------------------------------------------------------
  // Queries
  // ------------------------------------------------------------------

  /** Returns the current tag name, or undefined when the path is empty. */
  public JsValue getCurrentTag() {
    return path.isEmpty() ? JsValue.UNDEFINED : path.get(path.size() - 1).tag;
  }

  /** Returns the current namespace, or null when the current tag has none. */
  public String getCurrentNamespace() {
    return path.isEmpty() ? null : path.get(path.size() - 1).namespace;
  }

  /** Returns the value of an attribute of the current node, or undefined. */
  public JsValue getAttrValue(String attrName) {
    if (path.isEmpty()) {
      return JsValue.UNDEFINED;
    }
    Node current = path.get(path.size() - 1);
    if (current.values == null) {
      return JsValue.UNDEFINED;
    }
    return current.values.get(attrName);
  }

  /** Returns true when the current node has the attribute, as the in operator does. */
  public boolean hasAttr(String attrName) {
    if (path.isEmpty()) {
      return false;
    }
    Node current = path.get(path.size() - 1);
    return current.values != null && current.values.hasProperty(attrName);
  }

  /** Returns the sibling position of the current node. */
  public int getPosition() {
    return path.isEmpty() ? -1 : path.get(path.size() - 1).position;
  }

  /** Returns the repeat counter of the current node. */
  public int getCounter() {
    return path.isEmpty() ? -1 : path.get(path.size() - 1).counter;
  }

  /** Returns the depth of the path. */
  public int getDepth() {
    return path.size();
  }

  /** Returns the path as an array of tag names. */
  public List<JsValue> toArray() {
    List<JsValue> tags = new ArrayList<>(path.size());
    for (Node node : path) {
      tags.add(node.tag);
    }
    return tags;
  }

  /** Returns the path as a string, with the namespaces and the default separator. */
  public String getPath() {
    if (pathStringCache != null) {
      return pathStringCache;
    }
    StringBuilder sb = new StringBuilder();
    for (int i = 0; i < path.size(); i++) {
      if (i > 0) {
        sb.append(separator);
      }
      Node node = path.get(i);
      if (node.namespace != null && !node.namespace.isEmpty()) {
        sb.append(node.namespace).append(':');
      }
      sb.append(node.tag.toDisplayString());
    }
    pathStringCache = sb.toString();
    return pathStringCache;
  }

  /** Returns the path as a string with the given separator, optionally without namespaces. */
  public String getPath(String separator, boolean includeNamespace) {
    String separatorToUse = separator == null || separator.isEmpty() ? this.separator : separator;
    if (separatorToUse.equals(this.separator) && includeNamespace) {
      return getPath();
    }
    StringBuilder sb = new StringBuilder();
    for (int i = 0; i < path.size(); i++) {
      if (i > 0) {
        sb.append(separatorToUse);
      }
      Node node = path.get(i);
      if (includeNamespace && node.namespace != null) {
        sb.append(node.namespace).append(':');
      }
      sb.append(node.tag.toDisplayString());
    }
    return sb.toString();
  }

  // ------------------------------------------------------------------
  // Matching
  // ------------------------------------------------------------------

  /** Returns true when the current path matches the expression. */
  public boolean matches(Expression expression) {
    List<Expression.Segment> segments = expression.segments();
    if (segments.isEmpty()) {
      return false;
    }
    if (expression.hasDeepWildcard()) {
      return matchWithDeepWildcard(segments);
    }
    return matchSimple(segments);
  }

  /** Matches a path and a pattern of the same length, segment by segment. */
  private boolean matchSimple(List<Expression.Segment> segments) {
    if (path.size() != segments.size()) {
      return false;
    }
    for (int i = 0; i < segments.size(); i++) {
      if (!matchSegment(segments.get(i), path.get(i), i == path.size() - 1)) {
        return false;
      }
    }
    return true;
  }

  /** Matches a pattern that contains a deep wildcard, from the end of the path. */
  private boolean matchWithDeepWildcard(List<Expression.Segment> segments) {
    int pathIndex = path.size() - 1;
    int segmentIndex = segments.size() - 1;
    while (segmentIndex >= 0 && pathIndex >= 0) {
      Expression.Segment segment = segments.get(segmentIndex);
      if (Expression.Segment.TYPE_DEEP_WILDCARD.equals(segment.type)) {
        segmentIndex--;
        if (segmentIndex < 0) {
          return true;
        }
        Expression.Segment next = segments.get(segmentIndex);
        boolean found = false;
        for (int i = pathIndex; i >= 0; i--) {
          if (matchSegment(next, path.get(i), i == path.size() - 1)) {
            pathIndex = i - 1;
            segmentIndex--;
            found = true;
            break;
          }
        }
        if (!found) {
          return false;
        }
      } else {
        if (!matchSegment(segment, path.get(pathIndex), pathIndex == path.size() - 1)) {
          return false;
        }
        pathIndex--;
        segmentIndex--;
      }
    }
    return segmentIndex < 0;
  }

  /** Matches one segment against one node of the path. */
  private boolean matchSegment(Expression.Segment segment, Node node, boolean isCurrentNode) {
    if (!"*".equals(segment.tag)
        && !(node.tag.isString() && segment.tag.equals(node.tag.asString()))) {
      return false;
    }
    if (segment.namespace != null) {
      if (!"*".equals(segment.namespace) && !segment.namespace.equals(node.namespace)) {
        return false;
      }
    }
    if (segment.attrName != null) {
      if (!isCurrentNode) {
        return false;
      }
      if (node.values == null || !node.values.hasProperty(segment.attrName)) {
        return false;
      }
      if (segment.attrValue != null) {
        String actual = node.values.get(segment.attrName).toDisplayString();
        if (!actual.equals(segment.attrValue)) {
          return false;
        }
      }
    }
    if (segment.position != null) {
      if (!isCurrentNode) {
        return false;
      }
      int counter = node.counter;
      if ("first".equals(segment.position)) {
        if (counter != 0) {
          return false;
        }
      } else if ("odd".equals(segment.position)) {
        if (counter % 2 != 1) {
          return false;
        }
      } else if ("even".equals(segment.position)) {
        if (counter % 2 != 0) {
          return false;
        }
      } else if ("nth".equals(segment.position)) {
        if (counter != segment.positionValue) {
          return false;
        }
      }
    }
    return true;
  }
}
