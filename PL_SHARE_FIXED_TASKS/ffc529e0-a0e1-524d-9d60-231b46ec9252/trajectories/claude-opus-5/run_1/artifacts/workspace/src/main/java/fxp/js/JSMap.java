/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js;

import java.util.LinkedHashMap;
import java.util.Map;

/**
 * A JavaScript {@code Map}.
 *
 * <p>Its entries are not properties, so it has no own enumerable property: writing one as JSON
 * gives {@code {}}.</p>
 */
public final class JSMap {

  private final Map<Object, Object> entries = new LinkedHashMap<>();

  /** Creates an empty map. */
  public JSMap() {
  }

  /**
   * Reads an entry.
   *
   * @param key the key
   * @return the value, or {@code null} for {@code undefined}
   */
  public Object get(Object key) {
    return entries.get(key);
  }

  /**
   * Writes an entry.
   *
   * @param key the key
   * @param value the value
   */
  public void set(Object key, Object value) {
    entries.put(key, value);
  }

  /**
   * Tells whether an entry exists.
   *
   * @param key the key
   * @return true when the map holds that key
   */
  public boolean has(Object key) {
    return entries.containsKey(key);
  }

  /**
   * The number of entries.
   *
   * @return the size
   */
  public int size() {
    return entries.size();
  }

  @Override
  public String toString() {
    return "[object Map]";
  }
}
