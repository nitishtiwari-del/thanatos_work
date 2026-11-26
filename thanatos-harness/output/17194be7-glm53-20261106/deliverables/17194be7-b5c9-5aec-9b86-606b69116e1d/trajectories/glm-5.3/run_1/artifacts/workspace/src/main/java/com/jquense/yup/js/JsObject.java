// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * A JavaScript object: an insertion-ordered map of string keys to values, with the runtime's own
 * property order (array indices first, ascending, then string keys in insertion order).
 */
public final class JsObject {
  private final LinkedHashMap<String, Object> map = new LinkedHashMap<>();

  public JsObject() {}

  public static JsObject of(Object... pairs) {
    JsObject o = new JsObject();
    for (int i = 0; i < pairs.length; i += 2) o.set((String) pairs[i], pairs[i + 1]);
    return o;
  }

  /** The array index encoded by the key, or -1 when the key is not an array index. */
  public static int arrayIndex(String key) {
    int length = key.length();
    if (length == 0 || length > 10) return -1;
    for (int i = 0; i < length; i++) {
      char c = key.charAt(i);
      if (c < '0' || c > '9') return -1;
    }
    if (length > 1 && key.charAt(0) == '0') return -1;
    long value = 0;
    for (int i = 0; i < length; i++) {
      value = value * 10 + (key.charAt(i) - '0');
      if (value > 0xFFFFFFFFL) return -1;
    }
    if (value >= 0xFFFFFFFEL) return -1; // the largest array index is 2^32 - 2
    return (int) value;
  }

  /** A key for the index, as the runtime writes array indices. */
  public static String keyOfIndex(long index) {
    return Long.toString(index);
  }

  public boolean has(String key) {
    return map.containsKey(key);
  }

  /** The member, with undefined (Java null) for absent keys. */
  public Object get(String key) {
    Object value = map.get(key);
    return value == JsNull.NULL ? JsNull.NULL : value;
  }

  public void set(String key, Object value) {
    if (value == null) {
      // Storing undefined deletes nothing in the runtime; keep the member with an undefined value
      // so that property order and has() stay truthful.
      map.put(key, null);
      return;
    }
    map.put(key, value);
  }

  public void delete(String key) {
    map.remove(key);
  }

  /** The runtime's Object.keys: array indices ascending, then string keys in insertion order. */
  public List<String> keys() {
    List<String> integerKeys = new ArrayList<>();
    List<String> stringKeys = new ArrayList<>();
    for (String key : map.keySet()) {
      int index = arrayIndex(key);
      if (index >= 0) integerKeys.add(key);
      else stringKeys.add(key);
    }
    integerKeys.sort((a, b) -> Long.compare(Long.parseLong(a), Long.parseLong(b)));
    List<String> keys = new ArrayList<>(integerKeys);
    keys.addAll(stringKeys);
    return keys;
  }

  /** The own members in the runtime's property order. */
  public List<Object> values() {
    List<Object> values = new ArrayList<>();
    for (String key : keys()) values.add(get(key));
    return values;
  }

  public int size() {
    return map.size();
  }

  public JsObject copy() {
    JsObject copy = new JsObject();
    for (Map.Entry<String, Object> entry : map.entrySet()) {
      copy.map.put(entry.getKey(), entry.getValue() == JsNull.NULL ? JsNull.NULL : entry.getValue());
    }
    return copy;
  }

  /** Object.assign(target, source), with the runtime's ToObject and own-member rules. */
  public static JsObject assign(JsObject target, Object source) {
    if (source == null || source == JsNull.NULL) return target;
    if (source instanceof JsObject o) {
      for (String key : o.keys()) target.set(key, o.get(key));
    } else if (source instanceof JsArray a) {
      for (int i = 0; i < a.size(); i++) {
        if (a.has(i)) target.set(keyOfIndex(i), a.get(i));
      }
      for (String key : a.extraKeys()) target.set(key, a.extra(key));
    } else if (source instanceof String s) {
      for (int i = 0; i < s.length(); i++) target.set(keyOfIndex(i), String.valueOf(s.charAt(i)));
    }
    return target;
  }

  @Override
  public String toString() {
    return JsString.toStringJs(this);
  }
}
