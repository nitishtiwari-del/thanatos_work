/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js;

import java.util.ArrayList;
import java.util.Collection;
import java.util.List;

/**
 * A JavaScript array.
 *
 * <p>Reading an index that is out of range gives {@code undefined} (Java {@code null}), as in
 * JavaScript. The arrays this port builds are always dense.</p>
 */
public final class JSArray {

  private final List<Object> items;

  /** Creates an empty array. */
  public JSArray() {
    this.items = new ArrayList<>();
  }

  /**
   * Creates an array holding the given values.
   *
   * @param values the initial elements
   */
  public JSArray(Collection<?> values) {
    this.items = new ArrayList<>(values);
  }

  /**
   * Creates an array holding the given values.
   *
   * @param values the initial elements
   * @return the new array
   */
  public static JSArray of(Object... values) {
    JSArray array = new JSArray();
    for (Object value : values) {
      array.push(value);
    }
    return array;
  }

  /**
   * Reads an element.
   *
   * @param index the index
   * @return the element, or {@code null} for {@code undefined}
   */
  public Object get(int index) {
    return index >= 0 && index < items.size() ? items.get(index) : null;
  }

  /**
   * Writes an element, growing the array with {@code undefined} elements when needed.
   *
   * @param index the index
   * @param value the value
   */
  public void set(int index, Object value) {
    while (items.size() <= index) {
      items.add(null);
    }
    items.set(index, value);
  }

  /**
   * Appends an element.
   *
   * @param value the value
   */
  public void push(Object value) {
    items.add(value);
  }

  /**
   * Removes and returns the last element.
   *
   * @return the removed element, or {@code null} when the array was empty
   */
  public Object pop() {
    return items.isEmpty() ? null : items.remove(items.size() - 1);
  }

  /**
   * The number of elements.
   *
   * @return the length
   */
  public int length() {
    return items.size();
  }

  /**
   * Shortens the array, as assigning to {@code length} does.
   *
   * @param length the new length, never more than the current one
   */
  public void truncate(int length) {
    while (items.size() > length) {
      items.remove(items.size() - 1);
    }
  }

  /**
   * The elements as a Java list.
   *
   * @return the live backing list
   */
  public List<Object> items() {
    return items;
  }

  @Override
  public String toString() {
    StringBuilder text = new StringBuilder();
    for (int i = 0; i < items.size(); i++) {
      if (i > 0) {
        text.append(',');
      }
      Object item = items.get(i);
      if (item != null && item != JSNull.NULL) {
        text.append(JS.toStr(item));
      }
    }
    return text.toString();
  }
}
