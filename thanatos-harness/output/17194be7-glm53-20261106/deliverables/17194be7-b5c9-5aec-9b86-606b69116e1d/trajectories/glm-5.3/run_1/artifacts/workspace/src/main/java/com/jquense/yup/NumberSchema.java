// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsNull;
import com.jquense.yup.js.JsNumber;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsString;
import java.util.LinkedHashMap;
import java.util.Map;

/** The schema of a number, with its bounds, its sign and its rounding. */
public class NumberSchema extends Schema {
  /** number(): the schema of a number. */
  public NumberSchema() {
    super("number", value -> value instanceof Double d && !d.isNaN(), null);

    withMutation(
        schema -> {
          schema.transform(NumberSchema::coerce);
          return null;
        });
  }

  @Override
  protected Schema newInstance() {
    return new NumberSchema();
  }

  /**
   * The coercion of a number: whitespace-free strings become numbers, everything else becomes
   * whatever the runtime's own parseFloat makes of it.
   */
  private static Object coerce(Schema ctx, Object value, Object originalValue) {
    if (!Js.truthy(ctx.spec().get("coerce"))) return value;

    Object parsed = value;
    if (parsed instanceof String string) {
      String stripped = stripWhitespace(string);
      if (stripped.isEmpty()) return Double.NaN;
      // don't use parseFloat to avoid positives on alpha-numeric strings
      parsed = JsNumber.toNumber(stripped);
    }

    // null -> NaN isn't useful; treat all nulls as null and let it fail on
    // nullability check vs TypeErrors
    if (ctx.isType(parsed) || parsed == JsNull.NULL) return parsed;

    return JsNumber.parseFloat(Js.stringify(Js.toPrimitive(parsed)));
  }

  /** The runtime's `string.replace(/\s/g, '')`. */
  private static String stripWhitespace(String string) {
    StringBuilder out = new StringBuilder();
    for (int i = 0; i < string.length(); i++) {
      char c = string.charAt(i);
      boolean low = c == '\t' || c == '\n' || c == '\u000B' || c == '\f' || c == '\r' || c == ' ';
      boolean high =
          c == '\u00a0'
              || c == '\u1680'
              || (c >= '\u2000' && c <= '\u200a')
              || c == '\u2028'
              || c == '\u2029'
              || c == '\u202f'
              || c == '\u205f'
              || c == '\u3000'
              || c == '\ufeff';
      if (low || high) continue;
      out.append(c);
    }
    return out.toString();
  }

  /** min(min, message = locale.min). */
  public NumberSchema min(Object min, Object message) {
    return (NumberSchema)
        test(
            new Object[] {
              StringSchema.testConfig(
                  "min",
                  message == null ? Locale.message("number", "min") : message,
                  JsObject.of("min", min),
                  Boolean.TRUE,
                  (context, value) -> Js.greaterOrEqual(value, context.resolve(min)),
                  Boolean.TRUE)
            });
  }

  /** max(max, message = locale.max). */
  public NumberSchema max(Object max, Object message) {
    return (NumberSchema)
        test(
            new Object[] {
              StringSchema.testConfig(
                  "max",
                  message == null ? Locale.message("number", "max") : message,
                  JsObject.of("max", max),
                  Boolean.TRUE,
                  (context, value) -> Js.lessOrEqual(value, context.resolve(max)),
                  Boolean.TRUE)
            });
  }

  /** lessThan(less, message = locale.lessThan). */
  public NumberSchema lessThan(Object less, Object message) {
    return (NumberSchema)
        test(
            new Object[] {
              StringSchema.testConfig(
                  "max",
                  message == null ? Locale.message("number", "lessThan") : message,
                  JsObject.of("less", less),
                  Boolean.TRUE,
                  (context, value) -> Js.lessThan(value, context.resolve(less)),
                  Boolean.TRUE)
            });
  }

  /** moreThan(more, message = locale.moreThan). */
  public NumberSchema moreThan(Object more, Object message) {
    return (NumberSchema)
        test(
            new Object[] {
              StringSchema.testConfig(
                  "min",
                  message == null ? Locale.message("number", "moreThan") : message,
                  JsObject.of("more", more),
                  Boolean.TRUE,
                  (context, value) -> Js.greaterThan(value, context.resolve(more)),
                  Boolean.TRUE)
            });
  }

  /** positive(msg = locale.positive). */
  public NumberSchema positive(Object message) {
    return moreThan(0.0, message == null ? Locale.message("number", "positive") : message);
  }

  /** negative(msg = locale.negative). */
  public NumberSchema negative(Object message) {
    return lessThan(0.0, message == null ? Locale.message("number", "negative") : message);
  }

  /** integer(message = locale.integer). */
  public NumberSchema integer(Object message) {
    return (NumberSchema)
        test(
            new Object[] {
              StringSchema.testConfig(
                  "integer",
                  message == null ? Locale.message("number", "integer") : message,
                  null,
                  Boolean.TRUE,
                  (context, value) -> JsNumber.isInteger(value) ? Boolean.TRUE : Boolean.FALSE)
            });
  }

  /** truncate(): the runtime's `value | 0`. */
  public NumberSchema truncate() {
    return (NumberSchema)
        transform(
            (schema, value, originalValue) ->
                !Js.isAbsent(value) ? (double) JsNumber.toInt32(toNumber(value)) : value);
  }

  private static double toNumber(Object value) {
    return Js.toNumber(value);
  }

  /** round(method?), with the runtime's own ceil, floor, round and trunc. */
  public NumberSchema round(Object method) {
    String name = "round";
    if (Js.truthy(method)) {
      if (!(method instanceof String string)) {
        throw com.jquense.yup.js.JsError.typeError("method?.toLowerCase is not a function");
      }
      name = JsString.toLowerCase(string);
    }
    if (name.isEmpty()) name = "round";
    if ("trunc".equals(name)) return truncate();

    String[] available = {"ceil", "floor", "round", "trunc"};
    boolean found = false;
    for (String option : available) {
      if (option.equals(name)) found = true;
    }
    if (!found) {
      throw com.jquense.yup.js.JsError.typeError(
          "Only valid options for round() are: " + String.join(", ", available));
    }

    final String fn = name;
    return (NumberSchema)
        transform(
            (schema, value, originalValue) -> !Js.isAbsent(value) ? math(fn, toNumber(value)) : value);
  }

  private static double math(String method, double value) {
    return switch (method) {
      case "ceil" -> Math.ceil(value);
      case "floor" -> Math.floor(value);
      case "trunc" -> JsNumber.trunc(value);
      default -> JsNumber.round(value);
    };
  }

  static {
    LinkedHashMap<String, Method> methods = new LinkedHashMap<>();
    methods.put("min", (s, a) -> ((NumberSchema) s).min(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("max", (s, a) -> ((NumberSchema) s).max(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("lessThan", (s, a) -> ((NumberSchema) s).lessThan(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("moreThan", (s, a) -> ((NumberSchema) s).moreThan(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("positive", (s, a) -> ((NumberSchema) s).positive(argOrNull(a, 0)));
    methods.put("negative", (s, a) -> ((NumberSchema) s).negative(argOrNull(a, 0)));
    methods.put("integer", (s, a) -> ((NumberSchema) s).integer(argOrNull(a, 0)));
    methods.put("truncate", (s, a) -> ((NumberSchema) s).truncate());
    methods.put("round", (s, a) -> ((NumberSchema) s).round(argOrNull(a, 0)));
    for (Map.Entry<String, Method> entry : methods.entrySet()) {
      register(NumberSchema.class, entry.getKey(), entry.getValue());
    }
  }
}
