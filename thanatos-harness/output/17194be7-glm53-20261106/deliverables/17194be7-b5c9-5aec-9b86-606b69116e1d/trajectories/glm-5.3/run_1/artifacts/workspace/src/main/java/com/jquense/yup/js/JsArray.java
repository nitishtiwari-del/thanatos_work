// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.util.ArrayList;
import java.util.BitSet;
import java.util.LinkedHashMap;
import java.util.List;

/** A JavaScript array, with its empty slots. */
public final class JsArray {
  private final List<Object> items = new ArrayList<>();
  private final BitSet present = new BitSet();
  private final LinkedHashMap<String, Object> extras = new LinkedHashMap<>();

  public static JsArray of(Object... values) {
    JsArray array = new JsArray();
    for (Object value : values) array.push(value);
    return array;
  }

  public static JsArray withLength(int length) {
    JsArray array = new JsArray();
    for (int i = 0; i < length; i++) {
      array.items.add(null);
    }
    return array;
  }

  public int size() {
    return items.size();
  }

  public boolean has(int index) {
    return index >= 0 && index < items.size() && present.get(index);
  }

  /** The element, with undefined (Java null) for empty slots. */
  public Object get(int index) {
    if (index < 0 || index >= items.size()) return null;
    Object value = items.get(index);
    return value == JsNull.NULL ? JsNull.NULL : value;
  }

  public void set(int index, Object value) {
    while (items.size() <= index) items.add(null);
    items.set(index, value == null ? null : value);
    present.set(index);
  }

  public void push(Object value) {
    set(items.size(), value);
  }

  /** Marks the slot as an empty slot. */
  public void hole(int index) {
    while (items.size() <= index) items.add(null);
    present.clear(index);
  }

  public Object extra(String key) {
    Object value = extras.get(key);
    return value == JsNull.NULL ? JsNull.NULL : value;
  }

  public void setExtra(String key, Object value) {
    extras.put(key, value);
  }

  public List<String> extraKeys() {
    return new ArrayList<>(extras.keySet());
  }

  /** The runtime's Object.keys over an array. */
  public List<String> keys() {
    List<String> keys = new ArrayList<>();
    for (int i = 0; i < items.size(); i++) if (present.get(i)) keys.add(JsObject.keyOfIndex(i));
    keys.addAll(extras.keySet());
    return keys;
  }

  public List<Object> elements() {
    List<Object> out = new ArrayList<>();
    for (int i = 0; i < items.size(); i++) out.add(get(i));
    return out;
  }

  public boolean isEmpty() {
    return items.isEmpty();
  }

  /** [].concat(x): arrays are spread, everything else is appended. */
  public JsArray concat(Object other) {
    JsArray out = new JsArray();
    for (int i = 0; i < items.size(); i++) {
      if (present.get(i)) out.push(get(i));
      else out.hole(out.size());
    }
    if (other instanceof JsArray a) {
      for (int i = 0; i < a.size(); i++) {
        if (a.has(i)) out.push(a.get(i));
        else out.hole(out.size());
      }
    } else {
      out.push(other);
    }
    return out;
  }

  @Override
  public String toString() {
    return JsString.toStringJs(this);
  }
}
