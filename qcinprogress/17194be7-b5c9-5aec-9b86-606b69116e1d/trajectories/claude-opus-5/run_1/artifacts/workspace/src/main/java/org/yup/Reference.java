/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import java.util.ArrayList;
import java.util.List;
import org.yup.js.JS;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSMembers;
import org.yup.js.JSObject;
import org.yup.js.JSUndefined;
import org.yup.util.PropertyExpr;

/** A reference to another value: a sibling field, the validated value or the context. */
public final class Reference implements JSMembers, JS.Stringly {
  private final String key;
  private final boolean isContext;
  private final boolean isValue;
  private final boolean isSibling;
  private final String path;
  /** {@code this.path && getter(this.path, true)}: the empty string for an empty path. */
  private final Object getter;
  private final Object map;

  public Reference(Object rawKey, Object options) {
    if (!(rawKey instanceof String)) {
      throw JSError.typeError("ref must be a string, got: " + JS.toStr(rawKey));
    }
    String given = (String) rawKey;
    this.key = given.trim();
    if (given.isEmpty()) throw JSError.typeError("ref must be a non-empty string");

    this.isContext = !key.isEmpty() && key.charAt(0) == '$';
    this.isValue = !key.isEmpty() && key.charAt(0) == '.';
    this.isSibling = !isContext && !isValue;
    int prefix = isContext || isValue ? 1 : 0;
    this.path = key.substring(Math.min(prefix, key.length()));
    this.getter = path.isEmpty() ? ""
        : JSFunction.of("getter", (self, args) ->
            PropertyExpr.getValue(path, JSFunction.arg(args, 0), true));
    this.map = JS.nullish(options) ? JSUndefined.VALUE : JS.get(options, "map");
  }

  public Reference(Object rawKey) {
    this(rawKey, JSUndefined.VALUE);
  }

  /** {@code Reference.isRef(value)}. */
  public static boolean isRef(Object value) {
    return JS.truthy(value) && JS.truthy(JS.get(value, "__isYupRef"));
  }

  public String key() {
    return key;
  }

  public Object path() {
    return path;
  }

  public boolean isContext() {
    return isContext;
  }

  public boolean isValue() {
    return isValue;
  }

  public boolean isSibling() {
    return isSibling;
  }

  /** {@code ref.getValue(value, parent, context)}. */
  public Object getValue(Object value, Object parent, Object context) {
    Object result = isContext ? context : isValue ? value : parent;
    if (JS.truthy(getter)) {
      result = PropertyExpr.getValue(path, JS.truthy(result) ? result : new JSObject(), true);
    }
    if (JS.truthy(map)) result = JS.call(map, "this.map", JSUndefined.VALUE, result);
    return result;
  }

  /** {@code ref.cast(value, options)}. */
  public Object cast(Object value, Object options) {
    Object parent = JS.nullish(options) ? JSUndefined.VALUE : JS.get(options, "parent");
    Object context = JS.nullish(options) ? JSUndefined.VALUE : JS.get(options, "context");
    return getValue(value, parent, context);
  }

  public Reference resolve() {
    return this;
  }

  /** {@code ref.describe()}. */
  public JSObject describe() {
    return JSObject.of("type", "ref", "key", key);
  }

  @Override
  public String jsToString() {
    return "Ref(" + key + ")";
  }

  @Override
  public Object getMember(String memberKey) {
    switch (memberKey) {
      case "key":
        return key;
      case "isContext":
        return isContext;
      case "isValue":
        return isValue;
      case "isSibling":
        return isSibling;
      case "path":
        return path;
      case "getter":
        return getter;
      case "map":
        return map;
      case "__isYupRef":
        return Boolean.TRUE;
      default:
        return JSUndefined.VALUE;
    }
  }

  @Override
  public boolean hasMember(String memberKey) {
    switch (memberKey) {
      case "key":
      case "isContext":
      case "isValue":
      case "isSibling":
      case "path":
      case "getter":
      case "map":
      case "__isYupRef":
        return true;
      default:
        return false;
    }
  }

  @Override
  public List<String> ownKeys() {
    List<String> keys = new ArrayList<>();
    keys.add("key");
    keys.add("isContext");
    keys.add("isValue");
    keys.add("isSibling");
    keys.add("path");
    keys.add("getter");
    keys.add("map");
    return keys;
  }

  @Override
  public String toString() {
    return jsToString();
  }
}
