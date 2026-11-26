// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.PropertyExpr;
import java.util.function.Function;

/**
 * A reference to another value in the object being validated, marked by its prefix: {@code $} for a context
 * member, {@code .} for the value itself, and anything else a sibling path.
 */
public class Reference implements com.jquense.yup.js.HasOwnKeys, com.jquense.yup.js.JsToString {
  static final String CONTEXT_PREFIX = "$";
  static final String VALUE_PREFIX = ".";

  final String key;
  final boolean context;
  final boolean value;
  final boolean sibling;
  final String path;
  private final Function<Object, Object> getter;
  private final Object map;

  /** ref(key, options): the key must be a non-empty string, and its options may hold a map function. */
  public Reference(Object key, Object options) {
    if (!(key instanceof String keyString)) {
      throw com.jquense.yup.js.JsThrow.typeError("ref must be a string, got: " + Strings.jsToString(key));
    }
    this.key = keyString.trim();
    if (keyString.isEmpty()) {
      throw com.jquense.yup.js.JsThrow.typeError("ref must be a non-empty string");
    }

    this.context = !this.key.isEmpty() && this.key.charAt(0) == CONTEXT_PREFIX.charAt(0);
    this.value = !this.key.isEmpty() && this.key.charAt(0) == VALUE_PREFIX.charAt(0);
    this.sibling = !this.context && !this.value;

    String prefix = this.context ? CONTEXT_PREFIX : this.value ? VALUE_PREFIX : "";
    this.path = this.key.substring(prefix.length());
    this.getter = !this.path.isEmpty() ? PropertyExpr.safeGetter(this.path) : null;
    this.map = options == null || options == Undefined.VALUE ? Undefined.VALUE : Js.getMember(options, "map");
  }

  /** The static marker of a reference: a reference, or a value with a truthy {@code __isYupRef} member. */
  public static boolean isRef(Object value) {
    if (value instanceof Reference) {
      return true;
    }
    if (value == null || value == Undefined.VALUE) {
      return false;
    }
    return Js.truthy(Js.getMember(value, "__isYupRef"));
  }

  public String key() {
    return key;
  }

  public boolean isContext() {
    return context;
  }

  public boolean isValue() {
    return value;
  }

  public boolean isSibling() {
    return sibling;
  }

  /** The reference's path, the key without its prefix. */
  public String pathString() {
    return path;
  }

  /** The reference's map function, undefined when the options hold none. */
  public Object map() {
    return map;
  }

  /**
   * getValue: the context, the value or the parent the reference points into, read through its path, and
   * mapped through its map function when it has one.
   */
  public Object getValue(Object value, Object parent, Object context) {
    Object result = this.context ? context : this.value ? value : parent;

    if (getter != null) {
      result = getter.apply(result == null || result == Undefined.VALUE ? new JsObject() : result);
    }

    if (Js.truthy(map)) {
      result = Js.callFunction(map, Undefined.VALUE, java.util.Arrays.asList(result), "this.map");
    }

    return result;
  }

  /** The reference's cast, the getValue of the options it is given. */
  public Object cast(Object value, Object options) {
    return getValue(value,
        options == null || options == Undefined.VALUE ? Undefined.VALUE : Js.getMember(options, "parent"),
        options == null || options == Undefined.VALUE ? Undefined.VALUE : Js.getMember(options, "context"));
  }

  /** The reference's resolve: itself. */
  public Object resolve() {
    return this;
  }

  /** The reference's description. */
  public JsObject describe() {
    return JsObject.of("type", "ref", "key", key);
  }

  /**
   * The reference's own members, in the order the original's class fields define them: the reference is a
   * value the command can print, and its members are what the printValue of it shows.
   */
  public java.util.List<String> keys() {
    return java.util.List.of("key", "isContext", "isValue", "isSibling", "path", "getter", "map");
  }

  /** The reference's member, as the runtime reads it. */
  public Object own(String name) {
    return switch (name) {
      case "key" -> key;
      case "isContext" -> context ? Boolean.TRUE : Boolean.FALSE;
      case "isValue" -> value ? Boolean.TRUE : Boolean.FALSE;
      case "isSibling" -> sibling ? Boolean.TRUE : Boolean.FALSE;
      case "path" -> path;
      case "getter" -> getter == null ? Undefined.VALUE
          : com.jquense.yup.js.JsFunction.named("getter", (self, args) -> {
            Object target = args.get(0);
            return getter.apply(target == null || target == Undefined.VALUE ? new JsObject() : target);
          });
      case "map" -> map == null ? Undefined.VALUE : map;
      default -> Undefined.VALUE;
    };
  }

  /** The reference's string form, which its prototype's {@code toString} defines. */
  @Override
  public String jsToString() {
    return "Ref(" + key + ")";
  }

  /** The reference's string form. */
  @Override
  public String toString() {
    return "Ref(" + key + ")";
  }
}
