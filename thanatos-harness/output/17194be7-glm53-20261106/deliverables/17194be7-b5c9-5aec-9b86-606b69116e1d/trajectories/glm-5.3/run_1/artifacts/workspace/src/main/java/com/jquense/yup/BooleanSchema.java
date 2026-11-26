// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsObject;
import java.util.LinkedHashMap;
import java.util.Map;

/** The schema of a boolean, with the true and false values its members coerce to. */
public class BooleanSchema extends Schema {
  /** boolean(): the schema of a boolean. */
  public BooleanSchema() {
    super("boolean", value -> value instanceof Boolean, null);

    withMutation(
        schema -> {
          schema.transform(BooleanSchema::coerce);
          return null;
        });
  }

  @Override
  protected Schema newInstance() {
    return new BooleanSchema();
  }

  /**
   * The boolean's own `default`, which hands its argument to the base's even when there is none,
   * so a boolean schema's `default()` is always the schema it returns and never the default value.
   */
  @Override
  public Object default_(Object[] args) {
    return clone(JsObject.of("default", args.length > 0 ? args[0] : null));
  }

  private static Object coerce(Schema ctx, Object value, Object originalValue) {
    if (Js.truthy(ctx.spec().get("coerce")) && !ctx.isType(value)) {
      String string = Js.stringify(value);
      if (string.matches("(?i)^(true|1)$")) return Boolean.TRUE;
      if (string.matches("(?i)^(false|0)$")) return Boolean.FALSE;
    }
    return value;
  }

  /** isTrue(message = locale.isValue). */
  public BooleanSchema isTrue(Object message) {
    return (BooleanSchema)
        test(
            new Object[] {
              StringSchema.testConfig(
                  "is-value",
                  message == null ? Locale.message("boolean", "isValue") : message,
                  JsObject.of("value", "true"),
                  null,
                  (context, value) -> Js.isAbsent(value) || Boolean.TRUE.equals(value),
                  Boolean.TRUE)
            });
  }

  /** isFalse(message = locale.isValue). */
  public BooleanSchema isFalse(Object message) {
    return (BooleanSchema)
        test(
            new Object[] {
              StringSchema.testConfig(
                  "is-value",
                  message == null ? Locale.message("boolean", "isValue") : message,
                  JsObject.of("value", "false"),
                  null,
                  (context, value) -> Js.isAbsent(value) || Boolean.FALSE.equals(value),
                  Boolean.TRUE)
            });
  }

  static {
    LinkedHashMap<String, Method> methods = new LinkedHashMap<>();
    methods.put("isTrue", (s, a) -> ((BooleanSchema) s).isTrue(argOrNull(a, 0)));
    methods.put("isFalse", (s, a) -> ((BooleanSchema) s).isFalse(argOrNull(a, 0)));
    for (Map.Entry<String, Method> entry : methods.entrySet()) {
      register(BooleanSchema.class, entry.getKey(), entry.getValue());
    }
  }
}
