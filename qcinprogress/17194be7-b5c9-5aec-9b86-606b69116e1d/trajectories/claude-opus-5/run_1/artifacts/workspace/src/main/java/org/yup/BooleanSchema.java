/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import org.yup.js.JS;
import org.yup.js.JSFunction;
import org.yup.js.JSRegExp;
import org.yup.js.JSUndefined;

/** {@code boolean()}: true and false, and the strings and numbers that coerce to them. */
public final class BooleanSchema extends Schema {
  private static final Proto PROTO = new Proto(Schema.baseProto());
  private static final JSRegExp TRUE = JSRegExp.of("^(true|1)$", "i");
  private static final JSRegExp FALSE = JSRegExp.of("^(false|0)$", "i");

  public BooleanSchema() {
    super("boolean", (schema, value) -> value instanceof Boolean, null);
    withMutation(schema -> {
      transform(JSFunction.of("", (self, args) -> {
        Object value = JSFunction.arg(args, 0);
        Schema ctx = (Schema) JSFunction.arg(args, 2);
        if (ctx.spec().coerce() && !ctx.isType(value)) {
          if (TRUE.test(JS.stringValue(value))) return Boolean.TRUE;
          if (FALSE.test(JS.stringValue(value))) return Boolean.FALSE;
        }
        return value;
      }));
      return null;
    });
  }

  private BooleanSchema(boolean shell) {
    super();
  }

  /**
   * {@code boolean().default(def)}. The TypeScript class overrides it to narrow its type, which
   * passes one argument on whether the caller gave one, so that {@code default()} with no
   * argument sets the default to undefined rather than reading it.
   */
  @Override
  public Object defaultMethod(Object... args) {
    return super.defaultMethod(args.length == 0 ? new Object[] {JSUndefined.VALUE} : args);
  }

  /** {@code boolean().isTrue(message)}. */
  public Schema isTrue(Object... args) {
    return isValue(Boolean.TRUE, "true", args);
  }

  /** {@code boolean().isFalse(message)}. */
  public Schema isFalse(Object... args) {
    return isValue(Boolean.FALSE, "false", args);
  }

  private Schema isValue(Boolean expected, String shown, Object[] args) {
    Object message = args.length > 0 && args[0] != JSUndefined.VALUE ? args[0]
        : Locale.BOOLEAN.get("isValue");
    return test(Test.TestConfig.of(
        "message", message,
        "name", "is-value",
        "exclusive", Boolean.TRUE,
        "params", org.yup.js.JSObject.of("value", shown),
        "test", JSFunction.of("test", (self, callArgs) -> {
          Object value = JSFunction.arg(callArgs, 0);
          return JS.nullish(value) || JS.strictEq(value, expected);
        })).raw());
  }

  @Override
  public Proto proto() {
    return PROTO;
  }

  /** The prototype {@code addMethod(boolean, ...)} extends. */
  public static Proto booleanProto() {
    return PROTO;
  }

  @Override
  protected Schema shell() {
    return new BooleanSchema(true);
  }
}
