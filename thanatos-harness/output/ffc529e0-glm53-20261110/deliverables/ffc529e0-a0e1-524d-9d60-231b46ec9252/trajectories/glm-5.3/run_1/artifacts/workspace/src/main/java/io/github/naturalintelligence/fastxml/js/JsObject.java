// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * A JavaScript object: an insertion-ordered map of own properties, optionally without
 * the Object.prototype that plain objects inherit from.
 *
 * <p>Property reads fall back to Object.prototype's methods for objects that have it, so
 * that a property such as {@code "toString"} behaves as the JavaScript original sees it:
 * inherited and truthy, but never an own property.</p>
 */
public class JsObject extends JsValue {

  private final LinkedHashMap<String, JsValue> properties;
  private final boolean nullPrototype;
  private JsValue xmlMetadata;

  /** Creates an object, choosing whether it inherits Object.prototype. */
  public JsObject(boolean nullPrototype) {
    this.properties = new LinkedHashMap<>();
    this.nullPrototype = nullPrototype;
  }

  /** Creates a plain object with the given properties, in order. */
  public static JsObject ofEntries(Object... nameValuePairs) {
    JsObject obj = object();
    for (int i = 0; i + 1 < nameValuePairs.length; i += 2) {
      obj.set((String) nameValuePairs[i], (JsValue) nameValuePairs[i + 1]);
    }
    return obj;
  }

  /** Creates a plain object from a Java map, in the map's iteration order. */
  public static JsObject from(Map<String, JsValue> map) {
    JsObject obj = object();
    for (Map.Entry<String, JsValue> entry : map.entrySet()) {
      obj.set(entry.getKey(), entry.getValue());
    }
    return obj;
  }

  /** Creates a plain object from a Java map of strings, in the map's iteration order. */
  public static JsObject fromStrings(Map<String, String> map) {
    JsObject obj = object();
    for (Map.Entry<String, String> entry : map.entrySet()) {
      obj.set(entry.getKey(), JsValue.of(entry.getValue()));
    }
    return obj;
  }

  @Override
  public boolean isObject() {
    return true;
  }

  /** Returns true when this object was created without a prototype. */
  public boolean hasNullPrototype() {
    return nullPrototype;
  }

  /** Returns true when the object has this own property. */
  public boolean containsKey(String name) {
    return properties.containsKey(name);
  }

  /** Defines or replaces an own property. */
  public void set(String name, JsValue value) {
    properties.put(name, value);
  }

  /** Defines an own property only when it is absent, as Object.assign's target allows. */
  public void setIfAbsent(String name, JsValue value) {
    properties.putIfAbsent(name, value);
  }

  /** Removes an own property. */
  public void remove(String name) {
    properties.remove(name);
  }

  /** Returns the value of an own property, or undefined. */
  public JsValue value(String name) {
    JsValue value = properties.get(name);
    return value != null ? value : UNDEFINED;
  }

  /**
   * Returns the own property entries in JavaScript's property order: array index names in
   * ascending numeric order, then the remaining names in insertion order.
   */
  public List<Map.Entry<String, JsValue>> entries() {
    List<Map.Entry<String, JsValue>> ordered = new ArrayList<>(properties.size());
    List<Map.Entry<String, JsValue>> indices = null;
    for (Map.Entry<String, JsValue> entry : properties.entrySet()) {
      if (isArrayIndex(entry.getKey())) {
        if (indices == null) {
          indices = new ArrayList<>();
        }
        indices.add(entry);
      } else {
        ordered.add(entry);
      }
    }
    if (indices != null) {
      indices.sort((first, second) -> Long.compareUnsigned(
          Long.parseLong(first.getKey()), Long.parseLong(second.getKey())));
      ordered.addAll(0, indices);
    }
    return ordered;
  }

  /** Returns the own property names in JavaScript's property order. */
  public List<String> keys() {
    List<String> keys = new ArrayList<>(properties.size());
    List<String> indices = null;
    for (String key : properties.keySet()) {
      if (isArrayIndex(key)) {
        if (indices == null) {
          indices = new ArrayList<>();
        }
        indices.add(key);
      } else {
        keys.add(key);
      }
    }
    if (indices != null) {
      indices.sort((first, second) ->
          Long.compareUnsigned(Long.parseLong(first), Long.parseLong(second)));
      keys.addAll(0, indices);
    }
    return keys;
  }

  /** Returns the own property values in JavaScript's property order. */
  public List<JsValue> values() {
    List<JsValue> values = new ArrayList<>(properties.size());
    for (Map.Entry<String, JsValue> entry : entries()) {
      values.add(entry.getValue());
    }
    return values;
  }

  /** Returns true when the name is one of JavaScript's array index property names. */
  private static boolean isArrayIndex(String name) {
    long index = JsStrings.parseIndex(name);
    return index >= 0 && index <= 4294967294L;
  }

  /** Returns the number of own properties. */
  public int size() {
    return properties.size();
  }

  /**
   * Returns the XML metadata the parser attaches behind its metadata symbol, or undefined.
   */
  public JsValue getXmlMetadata() {
    return xmlMetadata != null ? xmlMetadata : UNDEFINED;
  }

  /** Attaches the XML metadata the parser stores behind its metadata symbol. */
  public void setXmlMetadata(JsValue metadata) {
    this.xmlMetadata = metadata;
  }

  /** Returns true when XML metadata is attached. */
  public boolean hasXmlMetadata() {
    return xmlMetadata != null;
  }

  /** Returns the underlying map, for direct iteration in ported code. */
  public LinkedHashMap<String, JsValue> properties() {
    return properties;
  }

  /**
   * Reads a property: own first, then Object.prototype's methods when this object has
   * a prototype, then undefined.
   */
  @Override
  public JsValue get(String name) {
    JsValue own = properties.get(name);
    if (own != null) {
      return own;
    }
    if (!nullPrototype && isObjectPrototypeName(name)) {
      return JsNativeFunction.prototypeMethod(name);
    }
    return UNDEFINED;
  }

  @Override
  public JsValue getOwn(String name) {
    return value(name);
  }

  @Override
  public void delete(String name) {
    properties.remove(name);
  }

  /** Returns true when the object or its prototype has the property, as the in operator does. */
  public boolean hasProperty(String name) {
    if (properties.containsKey(name)) {
      return true;
    }
    return !nullPrototype && JsNativeFunction.isObjectPrototypeName(name);
  }

  /**
   * Copies the own enumerable properties of the value into the target, as the runtime's
   * Object.assign does: the entries of an object or array, the index entries of a string
   * and the properties a host object carries.
   */
  public static void assignFrom(JsObject target, JsValue value) {
    if (value == null || value.isUndefined() || value.isNull()) {
      return;
    }
    if (value.isString()) {
      String text = value.asString();
      for (int i = 0; i < text.length(); i++) {
        target.set(Integer.toString(i), JsValue.of(String.valueOf(text.charAt(i))));
      }
      return;
    }
    if (value.isArray()) {
      for (int i = 0; i < value.length(); i++) {
        target.set(Integer.toString(i), value.getElement(i));
      }
      return;
    }
    if (value.isObject()) {
      for (String key : value.asObject().keys()) {
        target.set(key, value.asObject().value(key));
      }
      return;
    }
    JsHost host = value.asHost();
    if (host != null) {
      for (String key : host.propertyNames()) {
        target.set(key, host.getProperty(key));
      }
    }
  }

  @Override
  public String toString() {
    return "[object Object]";
  }
}
