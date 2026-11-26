/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import org.yup.js.JS;
import org.yup.js.JSObject;
import org.yup.util.CloneDeep;

/** The settings of a schema: {@code schema.spec}, which message functions can read. */
public final class Spec extends JSObject {
  /** The spec every schema starts from, with the overrides a subclass passes in. */
  public static Spec defaults(JSObject overrides) {
    Spec spec = new Spec();
    spec.put("strip", Boolean.FALSE);
    spec.put("strict", Boolean.FALSE);
    spec.put("abortEarly", Boolean.TRUE);
    spec.put("recursive", Boolean.TRUE);
    spec.put("disableStackTrace", Boolean.FALSE);
    spec.put("nullable", Boolean.FALSE);
    spec.put("optional", Boolean.TRUE);
    spec.put("coerce", Boolean.TRUE);
    if (overrides != null) spec.putAll(overrides);
    return spec;
  }

  /** {@code cloneDeep({ ...this, ...overrides })}. */
  public Spec cloneWith(JSObject overrides) {
    Spec merged = new Spec();
    merged.putAll(this);
    if (overrides != null) merged.putAll(overrides);
    Spec out = new Spec();
    for (String key : merged.keys()) out.put(key, CloneDeep.clone(merged.get(key)));
    return out;
  }

  public boolean coerce() {
    return JS.truthy(get("coerce"));
  }

  public boolean nullable() {
    return JS.truthy(get("nullable"));
  }

  public boolean optional() {
    return JS.truthy(get("optional"));
  }

  public boolean strip() {
    return JS.truthy(get("strip"));
  }

  public Object strict() {
    return get("strict");
  }

  public Object abortEarly() {
    return get("abortEarly");
  }

  public Object recursive() {
    return get("recursive");
  }

  public Object disableStackTrace() {
    return get("disableStackTrace");
  }

  public Object label() {
    return get("label");
  }

  public Object meta() {
    return get("meta");
  }

  public Object defaultValue() {
    return get("default");
  }

  public boolean hasDefault() {
    return has("default");
  }

  public Object types() {
    return get("types");
  }
}
