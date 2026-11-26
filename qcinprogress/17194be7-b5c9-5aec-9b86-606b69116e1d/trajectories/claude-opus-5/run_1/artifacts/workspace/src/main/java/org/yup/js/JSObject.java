/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;

/**
 * A plain JavaScript object: string-keyed properties that remember their insertion order. Integer
 * index keys come first, in ascending numeric order, as they do in JavaScript.
 */
public class JSObject {
  private final LinkedHashMap<String, Object> props = new LinkedHashMap<>();

  public JSObject() {}

  public static JSObject of(Object... keyValues) {
    JSObject out = new JSObject();
    for (int i = 0; i < keyValues.length; i += 2) out.put((String) keyValues[i], keyValues[i + 1]);
    return out;
  }

  /** The value of an own property, or {@code undefined}. */
  public Object get(String key) {
    Object value = props.get(key);
    return value == null && !props.containsKey(key) ? JSUndefined.VALUE : value;
  }

  public void put(String key, Object value) {
    props.put(key, value);
  }

  /** {@code Object.assign(this, source)}. */
  public void putAll(JSObject source) {
    for (String key : source.keys()) put(key, source.get(key));
  }

  public boolean has(String key) {
    return props.containsKey(key);
  }

  public void delete(String key) {
    props.remove(key);
  }

  public int size() {
    return props.size();
  }

  /** {@code Object.keys(this)} in JavaScript property order. */
  public List<String> keys() {
    List<String> indexes = null;
    for (String key : props.keySet()) {
      if (isArrayIndex(key)) {
        if (indexes == null) indexes = new ArrayList<>();
        indexes.add(key);
      }
    }
    if (indexes == null) return new ArrayList<>(props.keySet());
    indexes.sort((a, b) -> Long.compare(Long.parseLong(a), Long.parseLong(b)));
    List<String> out = new ArrayList<>(props.size());
    out.addAll(indexes);
    for (String key : props.keySet()) {
      if (!isArrayIndex(key)) out.add(key);
    }
    return out;
  }

  /** Whether a property name is a canonical array index (0 .. 2^32 - 2). */
  public static boolean isArrayIndex(String key) {
    int length = key.length();
    if (length == 0 || length > 10) return false;
    if (key.charAt(0) == '0' && length > 1) return false;
    for (int i = 0; i < length; i++) {
      char c = key.charAt(i);
      if (c < '0' || c > '9') return false;
    }
    return Long.parseLong(key) < 4294967295L;
  }

  /** A shallow copy, as {@code { ...this }} makes. */
  public JSObject copy() {
    JSObject out = new JSObject();
    out.putAll(this);
    return out;
  }

  @Override
  public String toString() {
    return "[object Object]";
  }
}
