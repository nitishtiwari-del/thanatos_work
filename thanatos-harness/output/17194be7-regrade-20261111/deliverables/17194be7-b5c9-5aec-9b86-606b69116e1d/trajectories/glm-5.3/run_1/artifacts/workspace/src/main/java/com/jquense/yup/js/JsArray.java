// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.util.ArrayList;
import java.util.List;

/**
 * A JavaScript array. Array elements are stored by index in a plain list; a slot holding {@link #HOLE} is an
 * empty slot (a hole) rather than a present value, which array methods such as map and concat must preserve.
 */
public class JsArray implements HasOwnKeys {
  /** Marker for an empty array slot. */
  public static final Object HOLE = new Object() {
    @Override
    public String toString() {
      return "<hole>";
    }
  };

  private final List<Object> elements;

  public JsArray() {
    this.elements = new ArrayList<>();
  }

  public JsArray(int size) {
    this.elements = new ArrayList<>(size);
    for (int i = 0; i < size; i++) {
      elements.add(HOLE);
    }
  }

  public static JsArray of(Object... values) {
    JsArray a = new JsArray();
    for (Object v : values) {
      a.push(v);
    }
    return a;
  }

  public int length() {
    return elements.size();
  }

  public Object get(int index) {
    return index >= 0 && index < elements.size() ? elements.get(index) : HOLE;
  }

  public boolean hasIndex(int index) {
    return index >= 0 && index < elements.size() && elements.get(index) != HOLE;
  }

  /** Raw slot value: the HOLE marker for an empty slot, undefined never stored. */
  public Object slot(int index) {
    return index >= 0 && index < elements.size() ? elements.get(index) : HOLE;
  }

  public void set(int index, Object value) {
    while (elements.size() <= index) {
      elements.add(HOLE);
    }
    elements.set(index, value);
  }

  public void push(Object value) {
    elements.add(value);
  }

  public boolean isEmpty() {
    return elements.isEmpty();
  }

  /** {@code i in arr}: the index is an own, present property. */
  public boolean in(int index) {
    return hasIndex(index);
  }

  @Override
  public List<String> keys() {
    List<String> keys = new ArrayList<>(elements.size());
    for (int i = 0; i < elements.size(); i++) {
      if (elements.get(i) != HOLE) {
        keys.add(String.valueOf(i));
      }
    }
    return keys;
  }

  @Override
  public Object own(String key) {
    // The length is an own, non-enumerable property of every array.
    if (key.equals("length")) {
      return (double) elements.size();
    }
    try {
      int index = Integer.parseInt(key);
      return hasIndex(index) ? elements.get(index) : Undefined.VALUE;
    } catch (NumberFormatException e) {
      return Undefined.VALUE;
    }
  }
}
