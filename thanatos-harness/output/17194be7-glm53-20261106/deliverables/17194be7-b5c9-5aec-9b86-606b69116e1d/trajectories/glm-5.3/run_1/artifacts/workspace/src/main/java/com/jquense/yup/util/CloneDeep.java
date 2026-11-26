// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Tweaked from <https://github.com/Kelin2025/nanoclone> (MIT), as the original was.
package com.jquense.yup.util;

import com.jquense.yup.Reference;
import com.jquense.yup.Schema;
import com.jquense.yup.Yup;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsDate;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsString;
import com.jquense.yup.js.regexp.JsRegExp;
import java.util.HashMap;
import java.util.Map;

/** The library's deep clone: schemas and references are shared, everything else is copied. */
public final class CloneDeep {
  private CloneDeep() {}

  /** clone(src): a copy of the value, or the value itself when it cannot be copied. */
  public static Object clone(Object src) {
    return clone(src, new HashMap<>());
  }

  private static Object clone(Object src, Map<Object, Object> seen) {
    // The original shares schemas and everything that is not an object, functions among them:
    // `typeof fn` is "function", not "object". References are objects, and clone like one.
    if (Yup.isSchema(src) || src == null || !Js.isObjectType(src)) return src;
    if (seen.containsKey(src)) return seen.get(src);

    if (src instanceof JsDate date) {
      JsDate copy = new JsDate(date.time());
      seen.put(src, copy);
      return copy;
    }
    if (src instanceof JsRegExp regex) {
      JsRegExp copy = new JsRegExp(regex.source(), regex.flags());
      seen.put(src, copy);
      return copy;
    }
    if (src instanceof JsArray array) {
      JsArray copy = new JsArray();
      seen.put(src, copy);
      for (int i = 0; i < array.size(); i++) {
        if (array.has(i)) copy.set(i, clone(array.get(i), seen));
        else copy.hole(i);
      }
      for (String key : array.extraKeys()) copy.setExtra(key, clone(array.extra(key), seen));
      return copy;
    }
    if (src instanceof JsObject object) {
      JsObject copy = new JsObject();
      seen.put(src, copy);
      for (String key : object.keys()) copy.set(key, clone(object.get(key), seen));
      return copy;
    }
    if (src instanceof com.jquense.yup.js.OwnMembers members) {
      // The library's own objects clone to a plain object of their members, the way the original's
      // Object.entries copy does.
      JsObject source = members.ownMembers();
      JsObject copy = new JsObject();
      seen.put(src, copy);
      for (String key : source.keys()) copy.set(key, clone(source.get(key), seen));
      return copy;
    }
    throw new IllegalStateException("Unable to clone " + JsString.toStringJs(src));
  }

  /** Whether the value has the own member `key`, in the runtime's own-property sense. */
  public static boolean hasOwn(Object value, String key) {
    if (value instanceof JsObject o) return o.has(key);
    if (value instanceof JsArray a) {
      int index = JsObject.arrayIndex(key);
      if (index >= 0) return a.has(index);
      return a.extra(key) != null || a.extraKeys().contains(key);
    }
    return false;
  }
}
