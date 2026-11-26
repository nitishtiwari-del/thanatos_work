// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.util.PropertyExpr;

/**
 * A reference to a value somewhere else: the context, the value itself or a sibling of it, read
 * along the path the key names.
 */
public class Reference implements com.jquense.yup.js.OwnMembers {
  private static final String CONTEXT_PREFIX = "$";
  private static final String VALUE_PREFIX = ".";

  /** The key as it was written, trimmed. */
  public final String key;

  /** Whether the key names the context. */
  public final boolean isContext;

  /** Whether the key names the value itself. */
  public final boolean isValue;

  /** Whether the key names a sibling of the value. */
  public final boolean isSibling;

  /** The path the key names, without its prefix. */
  public final String path;

  private final PropertyExpr.Getter getter;

  /** The map the reference applies to what it reads, a function or undefined. */
  public final Object map;

  /** new Reference(key, options). */
  public Reference(Object key, Object options) {
    if (!(key instanceof String string)) {
      throw JsError.typeError("ref must be a string, got: " + Js.stringify(key));
    }

    this.key = com.jquense.yup.js.JsString.trim(string);

    if (string.isEmpty()) {
      throw JsError.typeError("ref must be a non-empty string");
    }

    this.isContext = this.key.startsWith(CONTEXT_PREFIX);
    this.isValue = this.key.startsWith(VALUE_PREFIX);
    this.isSibling = !this.isContext && !this.isValue;

    String prefix =
        this.isContext ? CONTEXT_PREFIX : this.isValue ? VALUE_PREFIX : "";
    this.path = this.key.substring(prefix.length());
    this.getter = path.isEmpty() ? null : PropertyExpr.getter(path, true);
    this.map = options instanceof com.jquense.yup.js.JsObject o ? o.get("map") : null;
  }

  /** The reference's options, as the front end builds them. */
  public static Object options(Object map) {
    return map == null ? null : com.jquense.yup.js.JsObject.of("map", map);
  }

  /** ref(key, options?). */
  public static Reference ref(Object key, Object options) {
    return new Reference(key, options);
  }

  /** Whether the key names a sibling of the value. */
  public boolean isSibling() {
    return isSibling;
  }

  /** The path the key names, without its prefix. */
  public String path() {
    return path;
  }

  /** The value the reference names. */
  public Object getValue(Object value, Object parent, Object context) {
    Object result = isContext ? context : isValue ? value : parent;

    if (getter != null) {
      result = getter.get(Js.or(result, new com.jquense.yup.js.JsObject()));
    }

    if (map != null && map != com.jquense.yup.js.JsNull.NULL) {
      if (!(map instanceof JsFunction function)) {
        throw com.jquense.yup.js.JsError.typeError("this.map is not a function");
      }
      result = function.call(null, new Object[] {result});
    }

    return result;
  }

  /** The value the reference names, with the options the cast carries. */
  public Object cast(Object value, Object options) {
    Object parent = options instanceof com.jquense.yup.js.JsObject o ? o.get("parent") : null;
    Object context = options instanceof com.jquense.yup.js.JsObject o ? o.get("context") : null;
    return getValue(value, parent, context);
  }

  /** A reference resolves to itself. */
  public Reference resolve() {
    return this;
  }

  /** The description of the reference. */
  public com.jquense.yup.js.JsObject describe() {
    return com.jquense.yup.js.JsObject.of("type", "ref", "key", key);
  }

  /** The members the runtime enumerates for a reference, in the order the constructor sets them. */
  public com.jquense.yup.js.JsObject ownMembers() {
    return com.jquense.yup.js.JsObject.of(
        "key", key,
        "isContext", isContext,
        "isValue", isValue,
        "isSibling", isSibling,
        "path", path,
        "getter", getterFunction(),
        "map", map);
  }

  /** The getter the reference reads along its path, a function or undefined. */
  private Object getterFunction() {
    return getter == null
        ? null
        : new com.jquense.yup.js.JsFunction("getter") {
          @Override
          public Object call(Object thisArg, Object[] args) {
            return getter.get(thisArg);
          }
        };
  }

  @Override
  public String toString() {
    return "Ref(" + key + ")";
  }

  /** Reference.isRef(value). */
  public static boolean isRef(Object value) {
    if (value instanceof Reference) return true;
    if (value == null || value == com.jquense.yup.js.JsNull.NULL) return false;
    if (!Js.isObjectLike(value)) return false;
    return Js.truthy(Js.ownMember(value, "__isYupRef"));
  }
}
