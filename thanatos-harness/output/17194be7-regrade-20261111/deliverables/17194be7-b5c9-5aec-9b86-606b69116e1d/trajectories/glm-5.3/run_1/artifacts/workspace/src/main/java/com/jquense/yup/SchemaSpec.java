// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.HasOwnKeys;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.JsValues;
import java.util.ArrayList;
import java.util.List;

/**
 * A schema's spec, the flags and settings its builder methods set, as a JavaScript object: the members keep
 * their insertion order, they are read and written by name, and cloning deep-clones their values.
 */
public final class SchemaSpec implements HasOwnKeys {
  private final java.util.LinkedHashMap<String, Object> props;

  private SchemaSpec(java.util.LinkedHashMap<String, Object> props) {
    this.props = props;
  }

  /** The spec of a new schema: the defaults, then the spec members the options name. */
  public SchemaSpec(com.jquense.yup.js.JsObject options) {
    this.props = new java.util.LinkedHashMap<>();
    props.put("strip", Boolean.FALSE);
    props.put("strict", Boolean.FALSE);
    props.put("abortEarly", Boolean.TRUE);
    props.put("recursive", Boolean.TRUE);
    props.put("disableStackTrace", Boolean.FALSE);
    props.put("nullable", Boolean.FALSE);
    props.put("optional", Boolean.TRUE);
    props.put("coerce", Boolean.TRUE);
    if (options != null) {
      for (String key : options.keys()) {
        // The type and the check are the schema's own fields, not spec members; a nested spec spreads in.
        if (key.equals("type") || key.equals("check")) {
          continue;
        }
        if (key.equals("spec")) {
          Object nested = options.get(key);
          if (nested instanceof com.jquense.yup.js.JsObject nestedOptions) {
            for (String nestedKey : nestedOptions.keys()) {
              props.put(nestedKey, nestedOptions.get(nestedKey));
            }
          }
          continue;
        }
        props.put(key, options.get(key));
      }
    }
  }

  /** The deep clone of the spec with an override's members on top, as clone() builds it. */
  public SchemaSpec cloneSpec(com.jquense.yup.js.JsObject override) {
    java.util.LinkedHashMap<String, Object> merged = new java.util.LinkedHashMap<>(props);
    if (override != null) {
      for (String key : override.keys()) {
        merged.put(key, override.get(key));
      }
    }
    // cloneDeep copies the values, so a default or a metadata object does not leak between schemas.
    java.util.LinkedHashMap<String, Object> cloned = new java.util.LinkedHashMap<>();
    for (java.util.Map.Entry<String, Object> entry : merged.entrySet()) {
      cloned.put(entry.getKey(), JsValues.cloneDeep(entry.getValue()));
    }
    return new SchemaSpec(cloned);
  }

  /** Object.assign of an override onto this spec, the mutation path of clone(). */
  public void assign(com.jquense.yup.js.JsObject override) {
    if (override != null) {
      for (String key : override.keys()) {
        props.put(key, override.get(key));
      }
    }
  }

  public Object get(String key) {
    return props.getOrDefault(key, Undefined.VALUE);
  }

  public boolean has(String key) {
    return props.containsKey(key);
  }

  public void set(String key, Object value) {
    props.put(key, value);
  }

  /** The flag members, read for their truthiness. */
  public boolean flag(String key) {
    return Js.truthy(get(key));
  }

  @Override
  public List<String> keys() {
    return new ArrayList<>(props.keySet());
  }

  @Override
  public Object own(String key) {
    return get(key);
  }

  @Override
  public String toString() {
    return "[object Object]";
  }
}
