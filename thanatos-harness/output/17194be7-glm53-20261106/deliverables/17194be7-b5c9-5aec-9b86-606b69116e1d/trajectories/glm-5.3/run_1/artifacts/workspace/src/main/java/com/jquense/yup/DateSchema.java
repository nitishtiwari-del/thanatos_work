// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsDate;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.util.ParseIsoDate;
import java.util.LinkedHashMap;
import java.util.Map;

/** The schema of a date, with its own ISO reader and its bounds. */
public class DateSchema extends Schema {
  /** The invalid date the schema casts unparseable values to, one shared instance. */
  public static final JsDate INVALID_DATE = JsDate.invalid();

  /** date(): the schema of a date. */
  public DateSchema() {
    super(
        "date",
        value -> value instanceof JsDate date && date.time() == date.time(),
        null);

    withMutation(
        schema -> {
          schema.transform(DateSchema::coerce);
          return null;
        });
  }

  @Override
  protected Schema newInstance() {
    return new DateSchema();
  }

  /**
   * The coercion of a date: an ISO 8601 string becomes the date it names, anything else the
   * runtime cannot read becomes the schema's own invalid date.
   */
  private static Object coerce(Schema ctx, Object value, Object originalValue) {
    // null -> InvalidDate isn't useful; treat all nulls as null and let it fail on
    // nullability check vs TypeErrors
    if (!Js.truthy(ctx.spec().get("coerce")) || ctx.isType(value) || value == com.jquense.yup.js.JsNull.NULL) {
      return value;
    }

    double time = ParseIsoDate.parseIsoDate(com.jquense.yup.js.JsString.toStringJs(value));

    // 0 is a valid timestamp equivalent to 1970-01-01T00:00:00Z, the unix epoch or before.
    return time == time ? new JsDate(time) : INVALID_DATE;
  }

  /** The date or the reference a bound takes, cast when it is neither. */
  private Object prepareParam(Object ref, String name) {
    if (!Reference.isRef(ref)) {
      Object cast = cast(ref, null);
      if (!typeCheck(cast)) {
        throw com.jquense.yup.js.JsError.typeError(
            "`" + name + "` must be a Date or a value that can be `cast()` to a Date");
      }
      return cast;
    }
    return ref;
  }

  /** min(min, message = locale.min). */
  public DateSchema min(Object min, Object message) {
    Object limit = prepareParam(min, "min");
    return (DateSchema)
        test(
            new Object[] {
              StringSchema.testConfig(
                  "min",
                  message == null ? Locale.message("date", "min") : message,
                  JsObject.of("min", min),
                  Boolean.TRUE,
                  (context, value) -> Js.greaterOrEqual(value, context.resolve(limit)),
                  Boolean.TRUE)
            });
  }

  /** max(max, message = locale.max). */
  public DateSchema max(Object max, Object message) {
    Object limit = prepareParam(max, "max");
    return (DateSchema)
        test(
            new Object[] {
              StringSchema.testConfig(
                  "max",
                  message == null ? Locale.message("date", "max") : message,
                  JsObject.of("max", max),
                  Boolean.TRUE,
                  (context, value) -> Js.lessOrEqual(value, context.resolve(limit)),
                  Boolean.TRUE)
            });
  }

  static {
    LinkedHashMap<String, Method> methods = new LinkedHashMap<>();
    methods.put("min", (s, a) -> ((DateSchema) s).min(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("max", (s, a) -> ((DateSchema) s).max(argOrNull(a, 0), argOrNull(a, 1)));
    for (Map.Entry<String, Method> entry : methods.entrySet()) {
      register(DateSchema.class, entry.getKey(), entry.getValue());
    }
  }
}
