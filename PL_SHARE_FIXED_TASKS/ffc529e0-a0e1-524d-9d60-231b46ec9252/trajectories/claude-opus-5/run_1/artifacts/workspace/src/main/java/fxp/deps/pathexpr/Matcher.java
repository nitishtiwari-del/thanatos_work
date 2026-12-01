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
import fxp.js.JSMap;
import fxp.js.JSObject;
import fxp.js.JSNull;

/**
 * Tracks the current path in a document and matches it against expressions.
 *
 * <p>The matcher keeps a stack of nodes from the root to the current tag. Only the current node
 * holds its attribute values; every node holds its position among its siblings and the number of
 * same-named siblings before it.</p>
 *
 * <p>The object keeps its members as properties, in the order the package assigns them, because a
 * callback may hand it to {@code JSON.stringify}.</p>
 */
public final class Matcher extends JSObject {

  private final MatcherView view;

  /** Creates a matcher with the default separator. */
  public Matcher() {
    put("separator", ".");
    put("path", new JSArray());
    put("siblingStacks", new JSArray());
    put("_pathStringCache", JSNull.NULL);
    this.view = new MatcherView(this);
    put("_view", view);
    put("_keptAttrs", new JSArray());
  }

  /**
   * The nodes of the current path.
   *
   * @return the path, from the root to the current tag
   */
  public JSArray path() {
    return (JSArray) get("path");
  }

  private JSArray siblingStacks() {
    return (JSArray) get("siblingStacks");
  }

  /**
   * Pushes a tag onto the path.
   *
   * @param tagName the tag name
   * @param attrValues the attribute values of the tag, or null for none
   * @param namespace the namespace of the tag, or null for none
   */
  public void push(Object tagName, Object attrValues, Object namespace) {
    put("_pathStringCache", JSNull.NULL);
    JSArray path = path();
    if (path.length() > 0) {
      ((JSObject) path.get(path.length() - 1)).put("values", null);
    }
    int currentLevel = path.length();
    JSObject level = (JSObject) siblingStacks().get(currentLevel);
    if (!JS.truthy(level)) {
      level = new JSObject();
      level.put("counts", new JSMap());
      level.put("total", 0.0);
      siblingStacks().set(currentLevel, level);
    }
    Object siblingKey = JS.truthy(namespace) ? JS.concat(JS.concat(namespace, ":"), tagName)
        : tagName;
    JSMap counts = (JSMap) level.get("counts");
    Object stored = counts.get(siblingKey);
    double counter = JS.truthy(stored) ? JS.toNumber(stored) : 0;
    Object position = level.get("total");
    counts.set(siblingKey, counter + 1);
    level.put("total", JS.toNumber(position) + 1);
    JSObject node = new JSObject();
    node.put("tag", tagName);
    node.put("position", position);
    node.put("counter", counter);
    if (namespace != null && namespace != JSNull.NULL) {
      node.put("namespace", namespace);
    }
    if (attrValues != null && attrValues != JSNull.NULL) {
      node.put("values", attrValues);
    }
    path.push(node);
  }

  /**
   * Pops the last tag from the path.
   *
   * @return the node that was removed, or null when the path was empty
   */
  public Object pop() {
    JSArray path = path();
    if (path.length() == 0) {
      return null;
    }
    put("_pathStringCache", JSNull.NULL);
    Object node = path.pop();
    if (siblingStacks().length() > path.length() + 1) {
      siblingStacks().truncate(path.length() + 1);
    }
    return node;
  }

  /**
   * Sets the attribute values of the current node, for attributes parsed after the push.
   *
   * @param attrValues the attribute values
   */
  public void updateCurrent(Object attrValues) {
    JSArray path = path();
    if (path.length() > 0 && attrValues != null && attrValues != JSNull.NULL) {
      ((JSObject) path.get(path.length() - 1)).put("values", attrValues);
    }
  }

  /**
   * The name of the current tag.
   *
   * @return the tag name, or null when the path is empty
   */
  public Object getCurrentTag() {
    JSArray path = path();
    return path.length() > 0 ? ((JSObject) path.get(path.length() - 1)).get("tag") : null;
  }

  /**
   * The namespace of the current tag.
   *
   * @return the namespace, or null when there is none
   */
  public Object getCurrentNamespace() {
    JSArray path = path();
    return path.length() > 0 ? ((JSObject) path.get(path.length() - 1)).get("namespace") : null;
  }

  /**
   * The value of an attribute of the current node.
   *
   * @param attrName the attribute name
   * @return the value, or null when there is none
   */
  public Object getAttrValue(Object attrName) {
    JSArray path = path();
    if (path.length() == 0) {
      return null;
    }
    Object values = ((JSObject) path.get(path.length() - 1)).get("values");
    if (values == null || values == JSNull.NULL) {
      return null;
    }
    return JS.getProperty(values, JS.toStr(attrName));
  }

  /**
   * Tells whether the current node has an attribute.
   *
   * @param attrName the attribute name
   * @return true when it has one
   */
  public boolean hasAttr(Object attrName) {
    JSArray path = path();
    if (path.length() == 0) {
      return false;
    }
    Object values = ((JSObject) path.get(path.length() - 1)).get("values");
    return values != null && values instanceof JSObject object && object.has(JS.toStr(attrName));
  }

  /**
   * The position of the current node among its siblings.
   *
   * @return the position, -1 when the path is empty
   */
  public Object getPosition() {
    JSArray path = path();
    if (path.length() == 0) {
      return -1.0;
    }
    Object position = ((JSObject) path.get(path.length() - 1)).get("position");
    return position == null || position == JSNull.NULL ? 0.0 : position;
  }

  /**
   * How many same-named siblings come before the current node.
   *
   * @return the counter, -1 when the path is empty
   */
  public Object getCounter() {
    JSArray path = path();
    if (path.length() == 0) {
      return -1.0;
    }
    Object counter = ((JSObject) path.get(path.length() - 1)).get("counter");
    return counter == null || counter == JSNull.NULL ? 0.0 : counter;
  }

  /**
   * The depth of the current path.
   *
   * @return how many tags are on the path
   */
  public int getDepth() {
    return path().length();
  }

  /**
   * The path as a string, joined with the matcher's separator.
   *
   * @return the path string
   */
  public String pathString() {
    Object cached = get("_pathStringCache");
    if (cached != JSNull.NULL && cached != null) {
      return JS.toStr(cached);
    }
    String result = join(JS.toStr(get("separator")), true);
    put("_pathStringCache", result);
    return result;
  }

  private String join(String separator, boolean includeNamespace) {
    StringBuilder text = new StringBuilder();
    JSArray path = path();
    for (int i = 0; i < path.length(); i++) {
      if (i > 0) {
        text.append(separator);
      }
      JSObject node = (JSObject) path.get(i);
      Object namespace = node.get("namespace");
      if (includeNamespace && JS.truthy(namespace)) {
        text.append(JS.toStr(namespace)).append(':').append(JS.toStr(node.get("tag")));
      } else {
        text.append(JS.toStr(node.get("tag")));
      }
    }
    return text.toString();
  }

  /** Empties the path. */
  public void reset() {
    put("_pathStringCache", JSNull.NULL);
    put("path", new JSArray());
    put("siblingStacks", new JSArray());
    put("_keptAttrs", new JSArray());
  }

  /**
   * Matches the current path against an expression.
   *
   * @param expression the expression
   * @return true when the path matches
   */
  public boolean matches(Expression expression) {
    JSArray segments = expression.segments();
    if (segments.length() == 0) {
      return false;
    }
    if (expression.hasDeepWildcard()) {
      return matchWithDeepWildcard(segments);
    }
    return matchSimple(segments);
  }

  /**
   * Matches the current path against any expression of a set.
   *
   * @param expressions the set
   * @return true when one of them matches
   */
  public boolean matchesAny(ExpressionSet expressions) {
    return expressions.matchesAny(this);
  }

  private boolean matchSimple(JSArray segments) {
    JSArray path = path();
    if (path.length() != segments.length()) {
      return false;
    }
    for (int i = 0; i < segments.length(); i++) {
      if (!matchSegment((JSObject) segments.get(i), (JSObject) path.get(i),
          i == path.length() - 1)) {
        return false;
      }
    }
    return true;
  }

  private boolean matchWithDeepWildcard(JSArray segments) {
    JSArray path = path();
    int pathIdx = path.length() - 1;
    int segIdx = segments.length() - 1;
    while (segIdx >= 0 && pathIdx >= 0) {
      JSObject segment = (JSObject) segments.get(segIdx);
      if (JS.strictEquals(segment.get("type"), "deep-wildcard")) {
        segIdx--;
        if (segIdx < 0) {
          return true;
        }
        JSObject nextSeg = (JSObject) segments.get(segIdx);
        boolean found = false;
        for (int i = pathIdx; i >= 0; i--) {
          if (matchSegment(nextSeg, (JSObject) path.get(i), i == path.length() - 1)) {
            pathIdx = i - 1;
            segIdx--;
            found = true;
            break;
          }
        }
        if (!found) {
          return false;
        }
      } else {
        if (!matchSegment(segment, (JSObject) path.get(pathIdx),
            pathIdx == path.length() - 1)) {
          return false;
        }
        pathIdx--;
        segIdx--;
      }
    }
    return segIdx < 0;
  }

  private boolean matchSegment(JSObject segment, JSObject node, boolean isCurrentNode) {
    Object tag = segment.get("tag");
    if (!JS.strictEquals(tag, "*") && !JS.strictEquals(tag, node.get("tag"))) {
      return false;
    }
    Object namespace = segment.get("namespace");
    if (namespace != null && !JS.strictEquals(namespace, "*")
        && !JS.strictEquals(namespace, node.get("namespace"))) {
      return false;
    }
    Object attrName = segment.get("attrName");
    if (attrName != null) {
      if (!isCurrentNode) {
        return false;
      }
      Object values = node.get("values");
      if (!JS.truthy(values)
          || !(values instanceof JSObject holder && holder.has(JS.toStr(attrName)))) {
        return false;
      }
      Object attrValue = segment.get("attrValue");
      if (attrValue != null) {
        Object actual = JS.getProperty(values, JS.toStr(attrName));
        if (!JS.toStr(actual).equals(JS.toStr(attrValue))) {
          return false;
        }
      }
    }
    Object position = segment.get("position");
    if (position != null) {
      if (!isCurrentNode) {
        return false;
      }
      Object stored = node.get("counter");
      double counter = stored == null || stored == JSNull.NULL ? 0 : JS.toNumber(stored);
      if (JS.strictEquals(position, "first") && counter != 0) {
        return false;
      } else if (JS.strictEquals(position, "odd") && counter % 2 != 1) {
        return false;
      } else if (JS.strictEquals(position, "even") && counter % 2 != 0) {
        return false;
      } else if (JS.strictEquals(position, "nth")
          && !JS.strictEquals(counter, segment.get("positionValue"))) {
        return false;
      }
    }
    return true;
  }

  /**
   * The read-only view of this matcher, which callbacks receive.
   *
   * @return the view, always the same instance
   */
  public MatcherView readOnly() {
    return view;
  }

  @Override
  public String constructorName() {
    return "Matcher";
  }

  @Override
  public String toString() {
    return pathString();
  }
}
