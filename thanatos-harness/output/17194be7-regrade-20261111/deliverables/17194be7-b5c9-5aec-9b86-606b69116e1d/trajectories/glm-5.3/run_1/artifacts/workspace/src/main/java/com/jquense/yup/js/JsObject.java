// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * A JavaScript object: own enumerable string-keyed properties in insertion order. Property order is part of the
 * ported behaviour, so the backing map preserves insertion order and deletions remove the position as well.
 */
public class JsObject implements HasOwnKeys {
  private final LinkedHashMap<String, Object> props;

  public JsObject() {
    this.props = new LinkedHashMap<>();
  }

  public static JsObject of(Object... pairs) {
    JsObject o = new JsObject();
    for (int i = 0; i + 1 < pairs.length; i += 2) {
      o.set((String) pairs[i], pairs[i + 1]);
    }
    return o;
  }

  /** A copy with the same properties in the same order (shallow, like a spread). */
  public static JsObject spread(Object... sources) {
    JsObject o = new JsObject();
    for (Object src : sources) {
      if (src != null && src != Undefined.VALUE) {
        o.assign((JsObject) src);
      }
    }
    return o;
  }

  public boolean has(String key) {
    return props.containsKey(key);
  }

  public Object get(String key) {
    return props.get(key);
  }

  /** Get a member falling back to undefined, as reading a missing property does. */
  public Object getOrUndefined(String key) {
    Object v = props.get(key);
    return v == null && !props.containsKey(key) ? Undefined.VALUE : v;
  }

  public void set(String key, Object value) {
    props.put(key, value);
  }

  public void delete(String key) {
    props.remove(key);
  }

  /** Object.assign: copies own properties of the source onto this object, in order. */
  public void assign(JsObject source) {
    for (Map.Entry<String, Object> e : source.props.entrySet()) {
      props.put(e.getKey(), e.getValue());
    }
  }

  public void assignValue(Object source) {
    if (source instanceof JsObject) {
      assign((JsObject) source);
    }
  }

  @Override
  public List<String> keys() {
    return Js.ownKeyOrder(new ArrayList<>(props.keySet()));
  }

  @Override
  public Object own(String key) {
    return getOrUndefined(key);
  }

  @Override
  public String toString() {
    return "[object Object]";
  }
}
