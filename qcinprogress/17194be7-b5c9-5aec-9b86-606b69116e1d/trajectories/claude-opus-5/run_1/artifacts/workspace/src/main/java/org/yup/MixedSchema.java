/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import org.yup.js.JS;
import org.yup.js.JSFunction;
import org.yup.js.JSObject;
import org.yup.js.JSUndefined;

/** {@code mixed()}: a schema that accepts anything, or whatever its check accepts. */
public final class MixedSchema extends Schema {
  private static final Proto PROTO = new Proto(Schema.baseProto());

  public MixedSchema(Object options) {
    this(normalize(options));
  }

  public MixedSchema() {
    this(JSUndefined.VALUE);
  }

  private MixedSchema(JSObject options) {
    super(options.get("type"), checkOf(options.get("check")), specOf(options));
  }

  private MixedSchema(boolean shell) {
    super();
  }

  /** {@code { type: 'mixed', check: returnsTrue, ...spec }}, or a bare check function. */
  private static JSObject normalize(Object options) {
    JSObject merged = new JSObject();
    merged.put("type", "mixed");
    if (options instanceof JSFunction) {
      merged.put("check", options);
      return merged;
    }
    merged.put("check", JSFunction.of("returnsTrue", (self, args) -> Boolean.TRUE));
    if (!JS.nullish(options)) {
      for (String key : JS.keys(options)) merged.put(key, JS.get(options, key));
    }
    return merged;
  }

  private static TypeCheck checkOf(Object check) {
    return (schema, value) -> JS.truthy(JS.call(check, "this._typeCheck", schema, value));
  }

  private static JSObject specOf(JSObject options) {
    Object spec = options.get("spec");
    if (!(spec instanceof JSObject)) return null;
    return (JSObject) spec;
  }

  @Override
  public Proto proto() {
    return PROTO;
  }

  /** The prototype {@code addMethod(mixed, ...)} extends. */
  public static Proto mixedProto() {
    return PROTO;
  }

  @Override
  protected Schema shell() {
    return new MixedSchema(true);
  }
}
