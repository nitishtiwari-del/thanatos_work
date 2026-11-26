// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from yup's date.ts.
package com.jquense.yup;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsDate;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Undefined;
import com.jquense.yup.util.ParseIsoDate;
import com.jquense.yup.util.PrintValue;

/**
 * date: the schema of dates, with the transform that parses ISO date strings and the min and max bounds.
 */
public class DateSchema extends Schema {
  /** The invalid date the transform falls back to, the original's DateSchema.INVALID_DATE. */
  public static final JsDate INVALID_DATE = JsDate.invalid();

  public DateSchema() {
    super("date", (self, v) -> v instanceof JsDate date && date.isValid(), null);

    withMutation(schema -> {
      schema.transform((self, args) -> {
        Schema ctx = (Schema) self;
        Object value = args.get(0);
        // null -> InvalidDate isn't useful; treat all nulls as null and let it fail on nullability vs
        // TypeErrors.
        if (!ctx.spec.flag("coerce") || ctx.isType(value) || value == null) {
          return value;
        }

        double parsed = ParseIsoDate.parseIsoDate(value);

        // 0 is a valid timestamp equivalent to 1970-01-01T00:00:00Z (unix epoch) or before.
        return Double.isNaN(parsed) ? INVALID_DATE : JsDate.of(parsed);
      });
      return null;
    });
  }

  @Override
  protected Schema blank() {
    return new DateSchema();
  }

  /**
   * The bound of min and max: a date, or a value the schema casts to one, which the original reports when the
   * cast does not hold.
   */
  private Object prepareParam(Object ref, String name) {
    if (!Reference.isRef(ref)) {
      Object cast = cast(ref, null);
      if (!typeCheck(cast)) {
        throw JsThrow.typeError(
            "`" + name + "` must be a Date or a value that can be `cast()` to a Date");
      }
      return cast;
    }
    return ref;
  }

  /** min: the schema of dates at or after the bound. */
  public DateSchema min(Object min, Object message) {
    Object limit = prepareParam(min, "min");
    return (DateSchema) test(testConfig(message == Undefined.VALUE ? Locale.date("min") : message,
        "min", true, JsObject.of("min", min), true,
        (self, args) -> Js.isGreaterThanOrEqual(args.get(0), ((Types.TestContext) self).resolve(limit))));
  }

  /** max: the schema of dates at or before the bound. */
  public DateSchema max(Object max, Object message) {
    Object limit = prepareParam(max, "max");
    return (DateSchema) test(testConfig(message == Undefined.VALUE ? Locale.date("max") : message,
        "max", true, JsObject.of("max", max), true,
        (self, args) -> Js.isLessThanOrEqual(args.get(0), ((Types.TestContext) self).resolve(limit))));
  }

  private static Validation.TestConfig testConfig(Object message, Object name, boolean exclusive,
      Object params, boolean skipAbsent, com.jquense.yup.js.JsFunction test) {
    Validation.TestConfig config = new Validation.TestConfig();
    config.message = message;
    config.name = name;
    config.exclusive = exclusive;
    config.params = params;
    config.skipAbsent = skipAbsent;
    config.test = test;
    return config;
  }

  /** The class is a schema; the runtime prints its name. */
  @Override
  public String toString() {
    return "[object " + type + "]";
  }

  // The shared builder methods, each answering the schema's own type, as the original's do.

  @Override
  public DateSchema label(Object label) {
    return (DateSchema) super.label(label);
  }

  @Override
  public DateSchema meta(Object metadata) {
    return (DateSchema) super.meta(metadata);
  }

  @Override
  public DateSchema strict(Object isStrict) {
    return (DateSchema) super.strict(isStrict);
  }

  @Override
  public DateSchema optional(Object message) {
    return (DateSchema) super.optional(message);
  }

  @Override
  public DateSchema defined(Object message) {
    return (DateSchema) super.defined(message);
  }

  @Override
  public DateSchema nullable(Object message) {
    return (DateSchema) super.nullable(message);
  }

  @Override
  public DateSchema nonNullable(Object message) {
    return (DateSchema) super.nonNullable(message);
  }

  @Override
  public DateSchema required(Object message) {
    return (DateSchema) super.required(message);
  }

  @Override
  public DateSchema notRequired() {
    return (DateSchema) super.notRequired();
  }

  @Override
  public DateSchema default$(Object def) {
    return (DateSchema) super.default$(def);
  }

  @Override
  public DateSchema transform(JsFunction fn) {
    return (DateSchema) super.transform(fn);
  }

  @Override
  public DateSchema test(Validation.TestConfig opts) {
    return (DateSchema) super.test(opts);
  }

  @Override
  public DateSchema when(Object keysOrOptions, Object optionsOrBuilder) {
    return (DateSchema) super.when(keysOrOptions, optionsOrBuilder);
  }

  @Override
  public DateSchema typeError(Object message) {
    return (DateSchema) super.typeError(message);
  }

  @Override
  public DateSchema oneOf(JsArray enums, Object message) {
    return (DateSchema) super.oneOf(enums, message);
  }

  @Override
  public DateSchema notOneOf(JsArray enums, Object message) {
    return (DateSchema) super.notOneOf(enums, message);
  }

  @Override
  public DateSchema strip(Object strip) {
    return (DateSchema) super.strip(strip);
  }
}
