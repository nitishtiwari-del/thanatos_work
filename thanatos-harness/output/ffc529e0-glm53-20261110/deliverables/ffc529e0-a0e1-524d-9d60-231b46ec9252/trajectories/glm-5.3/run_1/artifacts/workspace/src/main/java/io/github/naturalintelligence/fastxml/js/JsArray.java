// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

import java.util.ArrayList;
import java.util.List;

/** A JavaScript array value. */
public class JsArray extends JsObject {

  private final List<JsValue> elements;

  public JsArray() {
    super(false);
    this.elements = new ArrayList<>();
  }

  public JsArray(List<JsValue> elements) {
    super(false);
    this.elements = elements;
  }

  /** Creates an array from the given values. */
  public static JsArray of(JsValue... values) {
    JsArray arr = new JsArray();
    for (JsValue value : values) {
      arr.push(value);
    }
    return arr;
  }

  @Override
  public boolean isArray() {
    return true;
  }

  /** Appends an element. */
  public void push(JsValue value) {
    elements.add(value);
  }

  /** Removes and returns the last element. */
  public JsValue pop() {
    if (elements.isEmpty()) {
      return UNDEFINED;
    }
    return elements.remove(elements.size() - 1);
  }

  /** Removes and returns the first element. */
  public JsValue shift() {
    if (elements.isEmpty()) {
      return UNDEFINED;
    }
    return elements.remove(0);
  }

  /** Returns the element at the index, or undefined. */
  public JsValue at(int index) {
    if (index < 0 || index >= elements.size()) {
      return UNDEFINED;
    }
    return elements.get(index);
  }

  /** Returns the number of elements. */
  public int size() {
    return elements.size();
  }

  /** Returns true when the array has no elements. */
  public boolean isEmpty() {
    return elements.isEmpty();
  }

  /** Returns the element list, for direct iteration in ported code. */
  public List<JsValue> elements() {
    return elements;
  }

  /** Returns a copy of the element list. */
  public List<JsValue> copy() {
    return new ArrayList<>(elements);
  }

  /** Returns true when the given string is a valid index within the array. */
  private int indexOf(String name) {
    return JsStrings.asArrayIndex(name, elements.size());
  }

  @Override
  public boolean containsKey(String name) {
    if ("length".equals(name)) {
      return true;
    }
    return indexOf(name) >= 0 || super.containsKey(name);
  }

  @Override
  public JsValue get(String name) {
    if ("length".equals(name)) {
      return JsValue.of(elements.size());
    }
    int index = indexOf(name);
    if (index >= 0) {
      return elements.get(index);
    }
    return super.get(name);
  }

  @Override
  public void set(String name, JsValue value) {
    if ("length".equals(name)) {
      return;
    }
    int index = indexOf(name);
    if (index >= 0) {
      elements.set(index, value);
      return;
    }
    long parsed = JsStrings.parseIndex(name);
    if (parsed >= 0 && parsed <= Integer.MAX_VALUE) {
      while (elements.size() < parsed) {
        elements.add(UNDEFINED);
      }
      if (parsed == elements.size()) {
        elements.add(value);
        return;
      }
    }
    super.set(name, value);
  }

  @Override
  public void delete(String name) {
    int index = indexOf(name);
    if (index >= 0) {
      elements.set(index, UNDEFINED);
      return;
    }
    super.delete(name);
  }

  @Override
  public List<String> keys() {
    List<String> keys = new ArrayList<>();
    for (int i = 0; i < elements.size(); i++) {
      keys.add(Integer.toString(i));
    }
    for (String key : super.keys()) {
      keys.add(key);
    }
    return keys;
  }

  @Override
  public String toString() {
    StringBuilder sb = new StringBuilder();
    for (int i = 0; i < elements.size(); i++) {
      if (i > 0) {
        sb.append(',');
      }
      JsValue element = elements.get(i);
      if (!element.isNull() && !element.isUndefined()) {
        sb.append(element.toDisplayString());
      }
    }
    return sb.toString();
  }
}
