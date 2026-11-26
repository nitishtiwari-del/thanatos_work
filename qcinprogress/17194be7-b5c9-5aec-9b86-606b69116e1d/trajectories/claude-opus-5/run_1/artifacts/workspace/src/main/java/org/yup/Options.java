/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import org.yup.js.JS;
import org.yup.js.JSObject;

/**
 * The options of a cast or a validation. One object stands for the cast, validate, resolve and
 * internal option types of the TypeScript sources, as they do at runtime.
 */
public final class Options extends JSObject {
  public static Options empty() {
    return new Options();
  }

  /** {@code { ...options }}, with {@code undefined} standing for a missing object. */
  public static Options from(Object source) {
    Options out = new Options();
    if (!JS.nullish(source)) {
      for (String key : JS.keys(source)) out.put(key, JS.get(source, key));
    }
    return out;
  }

  /** A copy of the options with one more member. */
  public Options with(String key, Object value) {
    Options out = from(this);
    out.put(key, value);
    return out;
  }

  public Object value() {
    return get("value");
  }

  public Object parent() {
    return get("parent");
  }

  public Object context() {
    return get("context");
  }

  public Object path() {
    return get("path");
  }

  public Object originalValue() {
    return get("originalValue");
  }

  public Object strict() {
    return get("strict");
  }

  public Object abortEarly() {
    return get("abortEarly");
  }

  public Object recursive() {
    return get("recursive");
  }

  public Object stripUnknown() {
    return get("stripUnknown");
  }

  public Object disableStackTrace() {
    return get("disableStackTrace");
  }

  public Object assertOption() {
    return get("assert");
  }

  public Object from() {
    return get("from");
  }

  public boolean sync() {
    return JS.truthy(get("sync"));
  }

  public Object index() {
    return get("index");
  }

  public Object key() {
    return get("key");
  }

  public boolean validating() {
    return JS.truthy(get("__validating"));
  }

  /** The path of a nested member, as the library builds it. */
  public String pathText() {
    Object path = path();
    return JS.truthy(path) ? JS.toStr(path) : "";
  }
}
