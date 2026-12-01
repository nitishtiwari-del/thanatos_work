// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * A host object: a value of one of the ported library's own kinds, such as a regular
 * expression, a path matcher or an entity decoder, carrying the arbitrary properties a
 * JavaScript object of that kind would have.
 */
public abstract class JsHost extends JsValue {

  private final LinkedHashMap<String, JsValue> properties = new LinkedHashMap<>();

  /** Defines or replaces an own property of the host object. */
  public void setProperty(String name, JsValue value) {
    properties.put(name, value);
  }

  /** Returns the value of an own property, or undefined. */
  public JsValue getProperty(String name) {
    JsValue value = properties.get(name);
    return value != null ? value : UNDEFINED;
  }

  /** Returns true when the host object has this own property. */
  public boolean hasOwnProperty(String name) {
    return properties.containsKey(name);
  }

  /** Returns the names of the host object's own properties, in insertion order. */
  public List<String> propertyNames() {
    return new ArrayList<>(properties.keySet());
  }

  /** Returns the host object's own property entries, in insertion order. */
  public List<Map.Entry<String, JsValue>> propertyEntries() {
    return new ArrayList<>(properties.entrySet());
  }

  @Override
  public boolean isObject() {
    return true;
  }

  @Override
  public JsValue get(String name) {
    return getProperty(name);
  }

  @Override
  public void set(String name, JsValue value) {
    setProperty(name, value);
  }

  @Override
  public void delete(String name) {
    properties.remove(name);
  }
}
