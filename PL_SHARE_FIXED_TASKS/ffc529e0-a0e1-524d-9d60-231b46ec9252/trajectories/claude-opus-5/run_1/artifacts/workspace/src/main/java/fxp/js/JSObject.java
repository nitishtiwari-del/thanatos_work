/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Set;

/**
 * A JavaScript object: an ordered map of string-keyed own properties.
 *
 * <p>Own property order follows JavaScript: keys that are array indices come first in ascending
 * numeric order, every other key keeps its insertion order. A property whose value is
 * {@code undefined} is stored as a {@code null} value and is still an own property, exactly as in
 * JavaScript.</p>
 *
 * <p>Objects created with {@code Object.create(null)} have no prototype, so they inherit nothing;
 * ordinary objects inherit the methods of {@code Object.prototype}, which a property read or an
 * {@code in} test can see.</p>
 */
public class JSObject {

  /** Enumerable-invisible members every ordinary object inherits from {@code Object.prototype}. */
  private static final Set<String> OBJECT_PROTOTYPE = Set.of(
      "constructor", "hasOwnProperty", "isPrototypeOf", "propertyIsEnumerable", "toLocaleString",
      "toString", "valueOf", "__defineGetter__", "__defineSetter__", "__lookupGetter__",
      "__lookupSetter__", "__proto__");

  private final LinkedHashMap<String, Object> props = new LinkedHashMap<>();
  private final boolean nullPrototype;
  private Object metadata;

  /** Creates an ordinary object, as the {@code {}} literal does. */
  public JSObject() {
    this(false);
  }

  /**
   * Creates an object with or without a prototype.
   *
   * @param nullPrototype true for an {@code Object.create(null)} object
   */
  public JSObject(boolean nullPrototype) {
    this.nullPrototype = nullPrototype;
  }

  /**
   * Creates a prototype-less object, as {@code Object.create(null)} does.
   *
   * @return the new object
   */
  public static JSObject withoutPrototype() {
    return new JSObject(true);
  }

  /**
   * Reads a property, following the prototype chain.
   *
   * @param key the property name
   * @return the value, or {@code null} for {@code undefined}
   */
  public Object get(String key) {
    Object own = props.get(key);
    if (own != null || props.containsKey(key)) {
      return own;
    }
    if (!nullPrototype && OBJECT_PROTOTYPE.contains(key)) {
      return inherited(key);
    }
    return null;
  }

  private Object inherited(String key) {
    if ("__proto__".equals(key)) {
      return new JSObject(true);
    }
    return (JSFunction) args -> null;
  }

  /**
   * Tells whether the object has an own property of that name.
   *
   * @param key the property name
   * @return true when the property is an own property
   */
  public boolean hasOwn(String key) {
    return props.containsKey(key);
  }

  /**
   * Tells whether the {@code in} operator finds that name.
   *
   * @param key the property name
   * @return true when the object or its prototype has the property
   */
  public boolean has(String key) {
    return props.containsKey(key) || (!nullPrototype && OBJECT_PROTOTYPE.contains(key));
  }

  /**
   * Writes a property, keeping the position of a property that already exists.
   *
   * @param key the property name
   * @param value the value, {@code null} for {@code undefined}
   */
  public void put(String key, Object value) {
    props.put(key, value);
  }

  /**
   * Deletes a property.
   *
   * @param key the property name
   */
  public void delete(String key) {
    props.remove(key);
  }

  /**
   * Own enumerable property names, in JavaScript's order.
   *
   * @return the keys, array indices first in ascending order
   */
  public List<String> keys() {
    List<String> indices = null;
    List<String> rest = null;
    for (String key : props.keySet()) {
      if (isArrayIndex(key)) {
        if (indices == null) {
          indices = new ArrayList<>();
        }
        indices.add(key);
      } else {
        if (rest == null) {
          rest = new ArrayList<>();
        }
        rest.add(key);
      }
    }
    if (indices == null) {
      return rest == null ? List.of() : rest;
    }
    indices.sort((a, b) -> Long.compare(Long.parseLong(a), Long.parseLong(b)));
    if (rest != null) {
      indices.addAll(rest);
    }
    return indices;
  }

  /**
   * The number of own enumerable properties, as {@code Object.keys(o).length} reports it.
   *
   * @return the property count
   */
  public int size() {
    return props.size();
  }

  /**
   * The metadata object held under {@code XMLParser.getMetaDataSymbol()}.
   *
   * @return the metadata, or {@code null} when the object carries none
   */
  public Object metadata() {
    return metadata;
  }

  /**
   * Sets the metadata object held under {@code XMLParser.getMetaDataSymbol()}.
   *
   * @param value the metadata object
   */
  public void setMetadata(Object value) {
    this.metadata = value;
  }

  /**
   * The name JavaScript reports for the object's constructor, used in error messages.
   *
   * @return the constructor name
   */
  public String constructorName() {
    return "Object";
  }

  @Override
  public String toString() {
    return "[object Object]";
  }

  /**
   * Tells whether a property name is an array index, which JavaScript orders first.
   *
   * @param key the property name
   * @return true for a canonical index below 2^32-1
   */
  public static boolean isArrayIndex(String key) {
    int length = key.length();
    if (length == 0 || length > 10) {
      return false;
    }
    if (key.charAt(0) == '0') {
      return length == 1;
    }
    for (int i = 0; i < length; i++) {
      char c = key.charAt(i);
      if (c < '0' || c > '9') {
        return false;
      }
    }
    return Long.parseLong(key) < 4294967295L;
  }
}
