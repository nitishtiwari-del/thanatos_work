/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import org.yup.js.JS;
import org.yup.js.JSDate;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSObject;
import org.yup.js.JSUndefined;
import org.yup.util.ParseIsoDate;

/** {@code date()}: dates, and the strings and numbers that coerce to them. */
public final class DateSchema extends Schema {
  private static final Proto PROTO = new Proto(Schema.baseProto());

  /** The one invalid date the cast falls back to, as the TypeScript sources share it. */
  public static final JSDate INVALID_DATE = JSDate.parse("");

  public DateSchema() {
    super("date", (schema, value) -> value instanceof JSDate && ((JSDate) value).isValid(), null);
    withMutation(schema -> {
      transform(JSFunction.of("", (self, args) -> {
        Object value = JSFunction.arg(args, 0);
        Schema ctx = (Schema) JSFunction.arg(args, 2);
        if (!ctx.spec().coerce() || ctx.isType(value) || value == null) return value;
        double parsed = ParseIsoDate.parseIsoDate(value);
        return !Double.isNaN(parsed) ? JSDate.ofTime(parsed) : INVALID_DATE;
      }));
      return null;
    });
  }

  private DateSchema(boolean shell) {
    super();
  }

  /** Casts a bound of {@code min} or {@code max}, unless it is a reference. */
  private Object prepareParam(Object bound, String name) {
    if (Reference.isRef(bound)) return bound;
    Object cast = cast(bound, null);
    if (!typeCheck.test(this, cast)) {
      throw JSError.typeError(
          "`" + name + "` must be a Date or a value that can be `cast()` to a Date");
    }
    return cast;
  }

  /** {@code date().min(min, message)}. */
  public Schema min(Object... args) {
    Object min = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object message = args.length > 1 && args[1] != JSUndefined.VALUE ? args[1]
        : Locale.DATE.get("min");
    Object limit = prepareParam(min, "min");
    return test(Test.TestConfig.of(
        "message", message,
        "name", "min",
        "exclusive", Boolean.TRUE,
        "params", JSObject.of("min", min),
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, callArgs) -> {
          TestContext ctx = (TestContext) self;
          return JS.ge(JSFunction.arg(callArgs, 0), ctx.resolve(limit));
        })).raw());
  }

  /** {@code date().max(max, message)}. */
  public Schema max(Object... args) {
    Object max = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object message = args.length > 1 && args[1] != JSUndefined.VALUE ? args[1]
        : Locale.DATE.get("max");
    Object limit = prepareParam(max, "max");
    return test(Test.TestConfig.of(
        "message", message,
        "name", "max",
        "exclusive", Boolean.TRUE,
        "params", JSObject.of("max", max),
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, callArgs) -> {
          TestContext ctx = (TestContext) self;
          return JS.le(JSFunction.arg(callArgs, 0), ctx.resolve(limit));
        })).raw());
  }

  @Override
  public Proto proto() {
    return PROTO;
  }

  /** The prototype {@code addMethod(date, ...)} extends. */
  public static Proto dateProto() {
    return PROTO;
  }

  @Override
  protected Schema shell() {
    return new DateSchema(true);
  }
}
