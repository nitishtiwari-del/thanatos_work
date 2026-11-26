/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import org.yup.js.JS;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSNumber;
import org.yup.js.JSObject;
import org.yup.js.JSRegExp;
import org.yup.js.JSUndefined;

/** {@code number()}: numbers, and the strings that coerce to them. */
public final class NumberSchema extends Schema {
  private static final Proto PROTO = new Proto(Schema.baseProto());
  private static final JSRegExp SPACE = JSRegExp.of("\\s", "g");
  private static final JSFunction NOTHING = JSFunction.of("", (self, args) -> "");

  public NumberSchema() {
    super("number", (schema, value) ->
        value instanceof Double && !Double.isNaN((Double) value), null);
    withMutation(schema -> {
      transform(JSFunction.of("", (self, args) -> {
        Object value = JSFunction.arg(args, 0);
        Schema ctx = (Schema) JSFunction.arg(args, 2);
        if (!ctx.spec().coerce()) return value;
        Object parsed = value;
        if (parsed instanceof String) {
          String text = SPACE.replace((String) parsed, NOTHING);
          if (text.isEmpty()) return Double.NaN;
          parsed = JSNumber.fromString(text);
        }
        if (ctx.isType(parsed) || parsed == null) return parsed;
        return JSNumber.parseFloat(JS.toStr(parsed));
      }));
      return null;
    });
  }

  private NumberSchema(boolean shell) {
    super();
  }

  /** {@code number().min(min, message)}. */
  public Schema min(Object... args) {
    Object min = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object message = args.length > 1 && args[1] != JSUndefined.VALUE ? args[1]
        : Locale.NUMBER.get("min");
    return limit("min", message, JSObject.of("min", min), min, true, false);
  }

  /** {@code number().max(max, message)}. */
  public Schema max(Object... args) {
    Object max = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object message = args.length > 1 && args[1] != JSUndefined.VALUE ? args[1]
        : Locale.NUMBER.get("max");
    return limit("max", message, JSObject.of("max", max), max, false, false);
  }

  /** {@code number().lessThan(less, message)}. */
  public Schema lessThan(Object... args) {
    Object less = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object message = args.length > 1 && args[1] != JSUndefined.VALUE ? args[1]
        : Locale.NUMBER.get("lessThan");
    return limit("max", message, JSObject.of("less", less), less, false, true);
  }

  /** {@code number().moreThan(more, message)}. */
  public Schema moreThan(Object... args) {
    Object more = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object message = args.length > 1 && args[1] != JSUndefined.VALUE ? args[1]
        : Locale.NUMBER.get("moreThan");
    return limit("min", message, JSObject.of("more", more), more, true, true);
  }

  private Schema limit(String name, Object message, JSObject params, Object bound,
      boolean lowerBound, boolean strictComparison) {
    return test(Test.TestConfig.of(
        "message", message,
        "name", name,
        "exclusive", Boolean.TRUE,
        "params", params,
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, callArgs) -> {
          TestContext ctx = (TestContext) self;
          Object value = JSFunction.arg(callArgs, 0);
          Object limit = ctx.resolve(bound);
          if (lowerBound) {
            return strictComparison ? JS.gt(value, limit) : JS.ge(value, limit);
          }
          return strictComparison ? JS.lt(value, limit) : JS.le(value, limit);
        })).raw());
  }

  /** {@code number().positive(message)}. */
  public Schema positive(Object... args) {
    Object message = args.length > 0 && args[0] != JSUndefined.VALUE ? args[0]
        : Locale.NUMBER.get("positive");
    return moreThan(0.0, message);
  }

  /** {@code number().negative(message)}. */
  public Schema negative(Object... args) {
    Object message = args.length > 0 && args[0] != JSUndefined.VALUE ? args[0]
        : Locale.NUMBER.get("negative");
    return lessThan(0.0, message);
  }

  /** {@code number().integer(message)}. */
  public Schema integer(Object... args) {
    Object message = args.length > 0 && args[0] != JSUndefined.VALUE ? args[0]
        : Locale.NUMBER.get("integer");
    return test(Test.TestConfig.of(
        "name", "integer",
        "message", message,
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, callArgs) -> {
          Object value = JSFunction.arg(callArgs, 0);
          return value instanceof Double && JSNumber.isInteger((Double) value);
        })).raw());
  }

  /** {@code number().truncate()}. */
  public Schema truncate() {
    return transform(JSFunction.of("", (self, args) -> {
      Object value = JSFunction.arg(args, 0);
      return !JS.nullish(value) ? (double) JSNumber.toInt32(JS.toNumber(value)) : value;
    }));
  }

  /** {@code number().round(method)}. */
  public Schema round(Object... args) {
    Object given = args.length > 0 ? args[0] : JSUndefined.VALUE;
    if (!JS.nullish(given) && !(given instanceof String)) {
      throw JSError.typeError("method?.toLowerCase is not a function");
    }
    Object lowered = JS.nullish(given) ? JSUndefined.VALUE
        : ((String) given).toLowerCase(java.util.Locale.ROOT);
    String method = JS.truthy(lowered) ? (String) lowered : "round";
    if (method.equals("trunc")) return truncate();
    if (!method.equals("ceil") && !method.equals("floor") && !method.equals("round")) {
      throw JSError.typeError("Only valid options for round() are: ceil, floor, round, trunc");
    }
    return transform(JSFunction.of("", (self, callArgs) -> {
      Object value = JSFunction.arg(callArgs, 0);
      if (JS.nullish(value)) return value;
      double number = JS.toNumber(value);
      switch (method) {
        case "ceil":
          return Math.ceil(number);
        case "floor":
          return Math.floor(number);
        default:
          return jsRound(number);
      }
    }));
  }

  /** {@code Math.round}, which rounds halves towards positive infinity. */
  private static double jsRound(double value) {
    if (Double.isNaN(value) || Double.isInfinite(value)) return value;
    double floor = Math.floor(value);
    double result = value - floor >= 0.5 ? floor + 1 : floor;
    return result == 0 && value < 0 ? -0.0 : result;
  }

  @Override
  public Proto proto() {
    return PROTO;
  }

  /** The prototype {@code addMethod(number, ...)} extends. */
  public static Proto numberProto() {
    return PROTO;
  }

  @Override
  protected Schema shell() {
    return new NumberSchema(true);
  }
}
