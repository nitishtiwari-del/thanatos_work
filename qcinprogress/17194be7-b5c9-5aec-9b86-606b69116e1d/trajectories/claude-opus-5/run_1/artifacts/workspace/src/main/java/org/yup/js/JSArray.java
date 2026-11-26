/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.js;

import java.util.ArrayList;
import java.util.Collection;
import java.util.List;

/** A JavaScript array, including empty slots (holes). */
public class JSArray {
  /** Marks an index that has no own property: an empty slot of a sparse array. */
  public static final Object HOLE = new Object() {
    @Override
    public String toString() {
      return "<hole>";
    }
  };

  private final ArrayList<Object> items;

  public JSArray() {
    items = new ArrayList<>();
  }

  public JSArray(int length) {
    items = new ArrayList<>(Math.max(length, 0));
    for (int i = 0; i < length; i++) items.add(HOLE);
  }

  public static JSArray of(Object... values) {
    JSArray out = new JSArray();
    for (Object value : values) out.push(value);
    return out;
  }

  public static JSArray from(Collection<?> values) {
    JSArray out = new JSArray();
    out.items.addAll(values);
    return out;
  }

  public int length() {
    return items.size();
  }

  public void setLength(int length) {
    while (items.size() > length) items.remove(items.size() - 1);
    while (items.size() < length) items.add(HOLE);
  }

  /** The element at an index, {@code undefined} for a hole or an out-of-range index. */
  public Object get(int index) {
    if (index < 0 || index >= items.size()) return JSUndefined.VALUE;
    Object value = items.get(index);
    return value == HOLE ? JSUndefined.VALUE : value;
  }

  /** The raw element, {@link #HOLE} for an empty slot. */
  public Object raw(int index) {
    if (index < 0 || index >= items.size()) return HOLE;
    return items.get(index);
  }

  public boolean hasIndex(int index) {
    return index >= 0 && index < items.size() && items.get(index) != HOLE;
  }

  public void set(int index, Object value) {
    while (items.size() <= index) items.add(HOLE);
    items.set(index, value);
  }

  public void push(Object value) {
    items.add(value);
  }

  public void pushAll(JSArray other) {
    items.addAll(other.items);
  }

  /** The elements with holes read as {@code undefined}. */
  public List<Object> toList() {
    List<Object> out = new ArrayList<>(items.size());
    for (int i = 0; i < items.size(); i++) out.add(get(i));
    return out;
  }

  public JSArray copy() {
    JSArray out = new JSArray();
    out.items.addAll(items);
    return out;
  }
}
