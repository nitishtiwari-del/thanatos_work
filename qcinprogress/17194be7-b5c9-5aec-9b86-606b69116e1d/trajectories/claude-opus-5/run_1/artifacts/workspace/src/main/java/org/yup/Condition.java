/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import java.util.List;
import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSUndefined;

/** One {@code when()} condition of a schema. */
public final class Condition implements org.yup.js.JSMembers {
  /** Chooses the schema to use from the values of the references. */
  public interface Builder {
    Object build(JSArray values, Schema base, Options options);
  }

  private final List<Reference> refs;
  private final Builder builder;

  public Condition(List<Reference> refs, Builder builder) {
    this.refs = refs;
    this.builder = builder;
  }

  /** {@code Condition.fromOptions(refs, config)}: the {@code is} / {@code then} form. */
  public static Condition fromOptions(List<Reference> refs, Object config) {
    Object then = JS.get(config, "then");
    Object otherwise = JS.get(config, "otherwise");
    if (!JS.truthy(then) && !JS.truthy(otherwise)) {
      throw JSError.typeError("either `then:` or `otherwise:` is required for `when()` conditions");
    }
    Object is = JS.get(config, "is");
    return new Condition(refs, (values, base, options) -> {
      boolean matches;
      if (is instanceof JSFunction) {
        matches = JS.truthy(((JSFunction) is).callWith(JSUndefined.VALUE, values.toList()));
      } else {
        matches = true;
        for (Object value : values.toList()) {
          if (!JS.strictEq(value, is)) {
            matches = false;
            break;
          }
        }
      }
      Object branch = matches ? then : otherwise;
      if (JS.nullish(branch)) return base;
      Object result = JS.call(branch, "branch", JSUndefined.VALUE, base);
      return JS.nullish(result) ? base : result;
    });
  }

  @Override
  public Object getMember(String key) {
    if (key.equals("refs")) return JSArray.from(refs);
    if (key.equals("fn")) return JSFunction.of("", (self, args) -> JSUndefined.VALUE);
    return JSUndefined.VALUE;
  }

  @Override
  public java.util.List<String> ownKeys() {
    return new java.util.ArrayList<>(java.util.Arrays.asList("refs", "fn"));
  }

  /** The schema this condition resolves to, starting from {@code base}. */
  public Schema resolve(Schema base, Options options) {
    JSArray values = new JSArray();
    for (Reference ref : refs) {
      values.push(ref.getValue(options == null ? JSUndefined.VALUE : options.value(),
          options == null ? JSUndefined.VALUE : options.parent(),
          options == null ? JSUndefined.VALUE : options.context()));
    }
    Object schema = builder.build(values, base, options);
    if (schema == JSUndefined.VALUE || schema == base) return base;
    if (!Yup.isSchema(schema)) throw JSError.typeError("conditions must return a schema object");
    if (!(schema instanceof ISchema)) {
      throw JSError.typeError("schema.resolve is not a function");
    }
    return ((ISchema) schema).resolve(options);
  }
}
