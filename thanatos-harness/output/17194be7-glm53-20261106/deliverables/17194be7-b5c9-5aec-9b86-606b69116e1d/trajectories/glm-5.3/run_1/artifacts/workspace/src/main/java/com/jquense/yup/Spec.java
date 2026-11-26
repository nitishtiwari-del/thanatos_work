// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.JsObject;
import com.jquense.yup.util.CloneDeep;

/**
 * The specification of a schema: a plain object of the flags and values its builder methods set.
 * A clone of a schema owns a deep copy of it, so that a builder method never mutates the schema it
 * was called on.
 */
public final class Spec {
  private final JsObject members;

  Spec(JsObject members) {
    this.members = members;
  }

  /** The spec a schema starts with, in the order the original writes its members. */
  public static Spec initial() {
    return initial(null);
  }

  /** The spec a schema starts with, with the members the schema type adds. */
  public static Spec initial(JsObject overrides) {
    JsObject members = new JsObject();
    members.set("strip", Boolean.FALSE);
    members.set("strict", Boolean.FALSE);
    members.set("abortEarly", Boolean.TRUE);
    members.set("recursive", Boolean.TRUE);
    members.set("disableStackTrace", Boolean.FALSE);
    members.set("nullable", Boolean.FALSE);
    members.set("optional", Boolean.TRUE);
    members.set("coerce", Boolean.TRUE);
    if (overrides != null) {
      for (String key : overrides.keys()) members.set(key, overrides.get(key));
    }
    return new Spec(members);
  }

  /** A member of the spec, undefined when it is absent. */
  public Object get(String key) {
    return members.get(key);
  }

  /** Sets a member of the spec. */
  public void set(String key, Object value) {
    members.set(key, value);
  }

  /** Whether the spec has the member. */
  public boolean has(String key) {
    return members.has(key);
  }

  /** The members of the spec, in their own order. */
  public java.util.List<String> keys() {
    return members.keys();
  }

  /** The spec as the plain object it is, which an error's parameters carry as their `spec`. */
  public JsObject asObject() {
    return members;
  }

  /** A deep copy of the spec, as a clone of a schema makes one. */
  public Spec copy() {
    Object copy = CloneDeep.clone(members);
    return new Spec(copy instanceof JsObject object ? object : new JsObject());
  }

  /** Object.assign(spec, overrides), which a clone in mutation mode performs. */
  void assign(JsObject overrides) {
    JsObject.assign(members, overrides);
  }
}
