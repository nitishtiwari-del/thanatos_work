/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 *
 * Tweaked from nanoclone (MIT).
 */
package org.yup.util;

import java.util.IdentityHashMap;
import java.util.Map;
import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSDate;
import org.yup.js.JSObject;
import org.yup.js.JSRegExp;
import org.yup.Yup;

/** A deep copy of a value; schemas, functions and primitives are kept as they are. */
public final class CloneDeep {
  private CloneDeep() {}

  public static Object clone(Object source) {
    return clone(source, new IdentityHashMap<>());
  }

  private static Object clone(Object source, Map<Object, Object> seen) {
    if (Yup.isSchema(source) || !JS.truthy(source) || !JS.typeOf(source).equals("object")) {
      return source;
    }
    if (seen.containsKey(source)) return seen.get(source);

    if (source instanceof JSDate) {
      JSDate copy = JSDate.ofTime(((JSDate) source).time());
      seen.put(source, copy);
      return copy;
    }
    if (source instanceof JSRegExp) {
      JSRegExp copy = JSRegExp.of((JSRegExp) source);
      seen.put(source, copy);
      return copy;
    }
    if (source instanceof JSArray) {
      JSArray from = (JSArray) source;
      JSArray copy = new JSArray(from.length());
      seen.put(source, copy);
      for (int i = 0; i < from.length(); i++) copy.set(i, clone(from.get(i), seen));
      return copy;
    }
    JSObject copy = new JSObject();
    seen.put(source, copy);
    for (String key : JS.keys(source)) copy.put(key, clone(JS.get(source, key), seen));
    return copy;
  }
}
